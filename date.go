package holidays

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Date is a Gregorian civil date. It has no time of day or timezone.
// Use ParseDate, NewDate or DateFrom to construct one.
type Date struct{ time.Time }

// NewDate constructs a date without normalizing an invalid month or day.
func NewDate(year int, month time.Month, day int) (Date, error) {
	if year < 1 || year > 9999 || month < 1 || month > 12 || day < 1 || day > 31 {
		return Date{}, fmt.Errorf("%w: %d-%02d-%02d", ErrInvalidDate, year, month, day)
	}
	d := ruleDate(year, int(month), day)
	if d.Month() != month {
		return Date{}, fmt.Errorf("%w: %d-%02d-%02d", ErrInvalidDate, year, month, day)
	}
	return d, nil
}

// ParseDate parses an ISO date in YYYY-MM-DD format.
func ParseDate(input string) (Date, error) {
	t, err := time.Parse(time.DateOnly, input)
	if err != nil || t.Year() < 1 {
		return Date{}, fmt.Errorf("%w: %q", ErrInvalidDate, input)
	}
	return Date{t}, nil
}

// DateFrom keeps the year, month and day in the time's own location.
func DateFrom(t time.Time) Date { return ruleDate(t.Year(), int(t.Month()), t.Day()) }

// String formats the date as YYYY-MM-DD.
func (d Date) String() string { return d.Time.Format(time.DateOnly) }

// AddDays returns the date n calendar days later. Negative values go backward.
func (d Date) AddDays(n int) Date { return Date{d.Time.AddDate(0, 0, n)} }

// Before reports whether d is earlier than other.
func (d Date) Before(other Date) bool { return d.Time.Before(other.Time) }

// After reports whether d is later than other.
func (d Date) After(other Date) bool { return d.Time.After(other.Time) }

// Equal reports whether both dates identify the same day.
func (d Date) Equal(other Date) bool { return d.Time.Equal(other.Time) }

// MarshalJSON encodes an ISO date, without a time or timezone.
func (d Date) MarshalJSON() ([]byte, error) { return json.Marshal(d.String()) }

// UnmarshalJSON decodes an ISO date.
func (d *Date) UnmarshalJSON(data []byte) error {
	var input string
	if err := json.Unmarshal(data, &input); err != nil {
		return err
	}
	value, err := ParseDate(input)
	if err != nil {
		return err
	}
	*d = value
	return nil
}

func rangeDate(input string, end bool) (Date, error) {
	switch len(input) {
	case 4:
		if end {
			return ParseDate(input + "-12-31")
		}
		return ParseDate(input + "-01-01")
	case 7:
		first, err := ParseDate(input + "-01")
		if err != nil {
			return Date{}, err
		}
		if end {
			return Date{first.Time.AddDate(0, 1, -1)}, nil
		}
		return first, nil
	default:
		return ParseDate(input)
	}
}

func ruleDate(year, month, day int) Date {
	return Date{time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)}
}

func parseRuleDate(input string) Date {
	words := strings.Fields(strings.ToLower(input))
	if len(words) == 5 && words[2] == "of" {
		year, _ := strconv.Atoi(words[4])
		month := 0
		for i := 1; i <= 12; i++ {
			if strings.ToLower(time.Month(i).String()) == words[3] {
				month = i
			}
		}
		first := ruleDate(year, month, 1)
		if words[0] == "last" {
			return Date{first.Time.AddDate(0, 1, 0)}.previous(words[1])
		}
		n := map[string]int{"first": 0, "second": 1, "third": 2, "fourth": 3, "fifth": 4}[words[0]]
		return first.subDay().next(words[1]).addDays(7 * n)
	}
	if len(words) == 3 && (words[0] == "next" || words[0] == "previous" || words[0] == "last") {
		base := parseRuleDate(words[2])
		if words[0] == "next" {
			return base.next(words[1])
		}
		return base.previous(words[1])
	}
	var year, month, day int
	if _, err := fmt.Sscanf(input, "%d-%d-%d", &year, &month, &day); err != nil {
		panic(ruleFailure{fmt.Errorf("%w: country rule %q", ErrInvalidDate, input)})
	}
	return ruleDate(year, month, day)
}

func weekdayNumber(target any) int {
	switch v := target.(type) {
	case int:
		return v
	case string:
		for i := 0; i < 7; i++ {
			if strings.EqualFold(time.Weekday(i).String(), v) {
				return i
			}
		}
	}
	panic("invalid weekday in country rule")
}

func (d Date) next(target any) Date {
	delta := (weekdayNumber(target) - d.weekday() + 7) % 7
	if delta == 0 {
		delta = 7
	}
	return d.addDays(delta)
}
func (d Date) previous(target any) Date {
	delta := (d.weekday() - weekdayNumber(target) + 7) % 7
	if delta == 0 {
		delta = 7
	}
	return d.subDays(delta)
}
func (d Date) modify(target string) Date {
	return d.addDays((weekdayNumber(target) - d.weekday() + 7) % 7)
}
func (d Date) addDays(n int) Date   { return d.AddDays(n) }
func (d Date) subDays(n int) Date   { return d.AddDays(-n) }
func (d Date) addDay() Date         { return d.AddDays(1) }
func (d Date) subDay() Date         { return d.AddDays(-1) }
func (d Date) addWeeks(n int) Date  { return d.AddDays(7 * n) }
func (d Date) subWeeks(n int) Date  { return d.AddDays(-7 * n) }
func (d Date) subWeek() Date        { return d.subWeeks(1) }
func (d Date) weekday() int         { return int(d.Weekday()) }
func (d Date) month() int           { return int(d.Month()) }
func (d Date) dayName() string      { return d.Weekday().String() }
func (d Date) toDateString() string { return d.String() }
func (d Date) format(pattern string) string {
	return d.Time.Format(strings.NewReplacer("Y", "2006", "m", "01", "d", "02").Replace(pattern))
}
func (d Date) isSunday() bool            { return d.Weekday() == time.Sunday }
func (d Date) isSaturday() bool          { return d.Weekday() == time.Saturday }
func (d Date) isFriday() bool            { return d.Weekday() == time.Friday }
func (d Date) isWeekend() bool           { return d.isSunday() || d.isSaturday() }
func (d Date) isWeekday() bool           { return !d.isWeekend() }
func (d Date) isMonday() bool            { return d.Weekday() == time.Monday }
func (d Date) isTuesday() bool           { return d.Weekday() == time.Tuesday }
func (d Date) isWednesday() bool         { return d.Weekday() == time.Wednesday }
func (d Date) isThursday() bool          { return d.Weekday() == time.Thursday }
func (d Date) isLeapYear() bool          { y := d.Year(); return y%4 == 0 && (y%100 != 0 || y%400 == 0) }
func (d Date) isSameDay(other Date) bool { return d.Equal(other) }
func (d Date) isBetween(a, b Date) bool  { return !d.Before(a) && !d.After(b) }
func (d Date) is(target string) bool {
	if target == "weekend" {
		return d.isWeekend()
	}
	if target == "weekday" {
		return !d.isWeekend()
	}
	return d.weekday() == weekdayNumber(target)
}
func (d Date) greaterThan(other Date) bool { return d.After(other) }
func (d Date) lessThan(other Date) bool    { return d.Before(other) }
func (d Date) isBefore(other Date) bool    { return d.Before(other) }
func (d Date) isAfter(other Date) bool     { return d.After(other) }
func (d Date) startOfWeek() Date           { return d.subDays((d.weekday() + 6) % 7) }
func (d Date) endOfWeek() Date             { return d.startOfWeek().addDays(6) }
func (d Date) firstOfMonth(target any) Date {
	return ruleDate(d.Year(), d.month(), 1).subDay().next(target)
}
func (d Date) day(day int) Date { return ruleDate(d.Year(), d.month(), day) }
