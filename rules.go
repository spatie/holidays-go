package holidays

import (
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type countryDefinition struct {
	locale           string
	regions          []string
	minimum, maximum int
	calculate        func(ruleContext, int) []Holiday
}

type builtinProvider struct{ code, region string }

// ruleFailure unwinds a failed built-in calculation, never a custom Provider.
// Only these typed failures are recovered. Programming panics remain panics.
type ruleFailure struct{ err error }

func (p builtinProvider) Holidays(year int) (items []Holiday, err error) {
	defer func() {
		if failure := recover(); failure != nil {
			if failure, ok := failure.(ruleFailure); ok {
				items = nil
				err = fmt.Errorf("holidays: %s %d: %w", p.code, year, failure.err)
			} else {
				panic(failure)
			}
		}
	}()
	definition := countryRegistry[p.code]
	if definition.minimum != 0 && (year < definition.minimum || year > definition.maximum) {
		return nil, fmt.Errorf("%w: %s supports %d–%d", ErrUnsupportedYear, p.code, definition.minimum, definition.maximum)
	}
	return definition.calculate(ruleContext{region: p.region, code: p.code}, year), nil
}

type ruleContext struct{ region, code string }

func (c ruleContext) easter(year int) Date         { return Easter(year) }
func (c ruleContext) orthodoxEaster(year int) Date { return OrthodoxEaster(year) }

// Easter calculates Western Easter, following PHP's easter_days convention
// of using the Julian rule through 1752 and the Gregorian rule afterward.
func Easter(year int) Date {
	if year <= 1752 {
		return julianEaster(year)
	}
	a := year % 19
	b := year / 100
	c := year % 100
	d := b / 4
	e := b % 4
	f := (b + 8) / 25
	g := (b - f + 1) / 3
	h := (19*a + b - d - g + 15) % 30
	i := c / 4
	k := c % 4
	l := (32 + 2*e + 2*i - h - k) % 7
	m := (a + 11*h + 22*l) / 451
	x := h + l - 7*m + 114
	return ruleDate(year, x/31, x%31+1)
}

func julianEaster(year int) Date {
	a := year % 4
	b := year % 7
	c := year % 19
	d := (19*c + 15) % 30
	e := (2*a + 4*b - d + 34) % 7
	return ruleDate(year, 3, 22).addDays(d + e)
}

// OrthodoxEaster calculates Julian Easter and converts it to a Gregorian date.
func OrthodoxEaster(year int) Date { return julianEaster(year).addDays(year/100 - year/400 - 2) }

func (c ruleContext) createDate(_ string, input string) Date { return parseRuleDate(input) }
func (c ruleContext) weekendToNextMonday(d Date) Date {
	if d.isWeekend() {
		return d.next(1)
	}
	return Date{}
}
func (c ruleContext) sundayToNextMonday(d Date) Date {
	if d.isSunday() {
		return d.addDay()
	}
	return Date{}
}
func (c ruleContext) observedChristmasDay(d Date) Date {
	if d.isWeekend() {
		return d.addDays(2)
	}
	return Date{}
}
func (c ruleContext) observedBoxingDay(d Date) Date { return c.observedChristmasDay(d) }

type dateTable map[int][]string

func optionalTableValue(table dateTable, year int) string {
	if values := table[year]; len(values) > 0 {
		return values[0]
	}
	return ""
}

func tableValue(table dateTable, year int) string {
	values := table[year]
	if len(values) == 0 {
		panic(ruleFailure{ErrUnsupportedYear})
	}
	return values[0]
}
func tableKeys(table dateTable) []int {
	keys := make([]int, 0, len(table))
	for key := range table {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
func (c ruleContext) getSingleDayHoliday(table dateTable, year int) Date {
	return parseRuleDate(fmt.Sprintf("%d-%s", year, tableValue(table, year)))
}
func multiDay(table dateTable, year, total int) [][]Date {
	if len(table[year]) == 0 {
		return nil
	}
	starts := []Date{}
	keys := tableKeys(table)
	if year > keys[0] {
		previous := table[year-1]
		if len(previous) == 0 {
			panic(ruleFailure{ErrUnsupportedYear})
		}
		last := previous[len(previous)-1]
		if parseRuleDate(fmt.Sprintf("%d-%s", year, last)).addDays(total-1).Year() != year {
			starts = append(starts, parseRuleDate(fmt.Sprintf("%d-%s", year-1, last)))
		}
	}
	for _, md := range table[year] {
		starts = append(starts, parseRuleDate(fmt.Sprintf("%d-%s", year, md)))
	}
	periods := make([][]Date, 0, len(starts))
	for _, start := range starts {
		days := make([]Date, total)
		for i := range days {
			days[i] = start.addDays(i)
		}
		periods = append(periods, days)
	}
	return periods
}
func (c ruleContext) getMultiDayHoliday(table dateTable, year, total int) [][]Date {
	return multiDay(table, year, total)
}
func convertPeriods(name string, year int, period []Date, kind Type, suffix, prefix string, includeEve bool) []Holiday {
	items := []Holiday{}
	if includeEve && len(period) > 0 {
		eve := period[0].subDay()
		if eve.Year() == year {
			items = append(items, makeHoliday(name+" Eve", eve, kind, ""))
		}
	}
	for i, day := range period {
		if day.Year() != year {
			continue
		}
		tail := ""
		if i > 0 {
			tail = fmt.Sprintf(" %s %d", suffix, i+1)
		}
		items = append(items, makeHoliday(prefix+name+tail, day, kind, ""))
	}
	return items
}

// LunarSystem selects the Chinese or Korean traditional lunar calendar.
type LunarSystem int

const (
	Chinese LunarSystem = iota
	Korean
)

//go:embed lunar.bin
var lunarData []byte

// LunarDate converts a non-leap lunar month and day to a Gregorian date.
// Data is generated from ICU 76.1 for related Gregorian years 1–9999.
func LunarDate(year, month, day int, system LunarSystem) (Date, error) {
	if year < 1 || year > 9999 || month < 1 || month > 12 || day < 1 || day > 30 || (system != Chinese && system != Korean) {
		return Date{}, fmt.Errorf("%w: lunar %d-%d-%d", ErrInvalidDate, year, month, day)
	}
	index := (int(system)*9999*12 + (year-1)*12 + month - 1) * 2
	offset := int(binary.LittleEndian.Uint16(lunarData[index : index+2]))
	return ruleDate(year, 1, 1).addDays(offset + day - 1), nil
}
func (c ruleContext) chineseToGregorianDate(input string, year int) Date {
	parts := strings.Split(input, "-")
	month, _ := strconv.Atoi(parts[0])
	day, _ := strconv.Atoi(parts[1])
	system := Chinese
	if c.code == "kr" {
		system = Korean
	}
	d, err := LunarDate(year, month, day, system)
	if err != nil {
		panic(ruleFailure{err})
	}
	return d
}

func islamicDate(year, month, day int) Date {
	// Tabular Islamic civil calendar, Friday epoch. Arithmetic is in whole days.
	days := 354*(year-1) + (3+11*year)/30 + 29*(month-1) + month/2 + day - 1
	return ruleDate(622, 7, 19).addDays(days)
}
func (c ruleContext) islamicToGregorianDate(input string, year int, nextYear ...bool) Date {
	if len(nextYear) > 0 && nextYear[0] {
		year++
	}
	start := ruleDate(year, 1, 1)
	hijri := int((int64(30)*int64(daysBetween(ruleDate(622, 7, 19), start)) + 10646) / 10631)
	for islamicDate(hijri+1, 1, 1).Before(start) || islamicDate(hijri+1, 1, 1).Equal(start) {
		hijri++
	}
	for islamicDate(hijri, 1, 1).After(start) {
		hijri--
	}
	parts := strings.Split(input, "-")
	month, _ := strconv.Atoi(parts[0])
	day, _ := strconv.Atoi(parts[1])
	return islamicDate(hijri, month, day)
}

//go:embed translations.json
var translationJSON []byte
var translationData = func() map[string]map[string]map[string]string {
	var value map[string]map[string]map[string]string
	if err := json.Unmarshal(translationJSON, &value); err != nil {
		panic(err)
	}
	return value
}()

func concat[T any](parts ...[]T) []T {
	var result []T
	for _, part := range parts {
		result = append(result, part...)
	}
	return result
}
func contains[T comparable](items []T, item T) bool { return slices.Contains(items, item) }
func filterSlice[T any](items []T, keep func(T) bool) []T {
	var result []T
	for _, item := range items {
		if keep(item) {
			result = append(result, item)
		}
	}
	return result
}
func filterKeys[T any](items map[string]T, keep func(string) bool) map[string]T {
	result := map[string]T{}
	for key, item := range items {
		if keep(key) {
			result[key] = item
		}
	}
	return result
}
func mapSlice[T, U any](items []T, convert func(T) U) []U {
	result := make([]U, len(items))
	for i, item := range items {
		result[i] = convert(item)
	}
	return result
}
func intRange(from, to int) []int {
	items := make([]int, to-from+1)
	for i := range items {
		items[i] = from + i
	}
	return items
}
func coalesce[T comparable](value, fallback T) T {
	var zero T
	if value == zero {
		return fallback
	}
	return value
}
