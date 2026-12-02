package holidays

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
)

func (c beninRules) getIslamicHolidays(year int, table dateTable, label string, total int) []Holiday {
	items := []Holiday{}
	counter := 0
	appendDays := func(start Date) {
		prefix := ""
		if counter > 0 {
			prefix = fmt.Sprintf("%d. ", counter+1)
		}
		for i := 0; i < total; i++ {
			day := start.addDays(i)
			if day.Year() == year {
				items = append(items, makeHoliday(fmt.Sprintf("%s%s - Jour %d", prefix, label, i+1), day, National, ""))
			}
		}
		counter++
	}
	if year != 1970 {
		previous := table[year-1]
		start := parseRuleDate(fmt.Sprintf("%d-%s", year-1, previous[len(previous)-1]))
		if start.addDays(total-1).Year() == year {
			appendDays(start)
		}
	}
	for _, md := range table[year] {
		appendDays(parseRuleDate(fmt.Sprintf("%d-%s", year, md)))
	}
	if year != 2037 {
		next := table[year+1]
		start := parseRuleDate(fmt.Sprintf("%d-%s", year+1, next[len(next)-1]))
		if start.subDay().Year() == year {
			appendDays(start)
		}
	}
	return items
}

func (c ethiopiaRules) singleDayIslamicHolidays(name string, table dateTable, year int) []Holiday {
	items := []Holiday{}
	for _, md := range table[year] {
		items = append(items, makeHoliday(name, parseRuleDate(fmt.Sprintf("%d-%s", year, md)), Religious, ""))
	}
	return items
}

func (c malaysiaRules) uniqueHolidays(items []Holiday) []Holiday {
	seen := map[string]bool{}
	return filterSlice(items, func(h Holiday) bool {
		key := h.Name + "|" + h.Date.String()
		if seen[key] {
			return false
		}
		seen[key] = true
		return true
	})
}

func (c japanRules) additionalHolidays(items []Holiday) []Holiday {
	occupied := map[Date]bool{}
	for _, h := range items {
		occupied[h.Date] = true
	}
	additional := []Holiday{}
	for _, h := range items {
		between := h.Date.addDay()
		if between.isSunday() || occupied[between] || !occupied[between.addDay()] {
			continue
		}
		occupied[between] = true
		additional = append(additional, makeHoliday("国民の休日", between, Observed, ""))
	}
	items = slices.Clone(items)
	slices.SortStableFunc(items, func(a, b Holiday) int { return a.Date.Compare(b.Date.Time) })
	for _, h := range items {
		if !h.Date.isSunday() {
			continue
		}
		substitute := h.Date.addDay()
		for occupied[substitute] {
			substitute = substitute.addDay()
		}
		occupied[substitute] = true
		additional = append(additional, makeHoliday("振替休日", substitute, Observed, ""))
	}
	return additional
}

func (c bulgariaRules) substituteHolidays(items []Holiday) []Holiday {
	items = slices.Clone(items)
	slices.SortStableFunc(items, func(a, b Holiday) int { return a.Date.Compare(b.Date.Time) })
	occupied := map[Date]bool{}
	for _, h := range items {
		occupied[h.Date] = true
	}
	substitutes := []Holiday{}
	for _, h := range items {
		if !h.Date.isWeekend() {
			continue
		}
		day := h.Date.addDay()
		for day.isWeekend() || occupied[day] {
			day = day.addDay()
		}
		occupied[day] = true
		substitutes = append(substitutes, makeHoliday(h.Name+" (неприсъствен ден)", day, National, ""))
	}
	return substitutes
}

func (c spainRules) regionHolidays(year int) []Holiday {
	if c.region == "" {
		return nil
	}
	var raw map[string]Date
	switch year {
	case 2022:
		raw = c.regionHolidays2022(year)
	case 2023:
		raw = c.regionHolidays2023(year)
	case 2024:
		raw = c.regionHolidays2024(year)
	case 2025:
		raw = c.regionHolidays2025(year)
	case 2026:
		raw = c.regionHolidays2026(year)
	case 2027:
		raw = c.regionHolidays2027(year)
	default:
		panic(ruleFailure{ErrUnsupportedYear})
	}
	items := make([]Holiday, 0, len(raw))
	names := make([]string, 0, len(raw))
	for name := range raw {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		items = append(items, makeHoliday(name, raw[name], Regional, c.region))
	}
	return items
}

func union[K comparable, V any](first, second map[K]V) map[K]V {
	result := make(map[K]V, len(first)+len(second))
	for key, value := range second {
		result[key] = value
	}
	for key, value := range first {
		result[key] = value
	}
	return result
}

func (c czechiaRules) allHolidays(year int) []Holiday {
	rules := []struct {
		name, md string
		applies  bool
	}{
		{"Nový rok", "01-01", year <= 2000},
		{"Nový rok; Den obnovy samostatného českého státu", "01-01", year >= 2001},
		{"Svátek práce", "05-01", true},
		{"Výročí osvobození Československa Sovětskou armádou", "05-09", year <= 1990},
		{"Den osvobození od fašismu", "05-08", year >= 1991 && year <= 2000},
		{"Den osvobození", "05-08", year >= 2001 && year <= 2003},
		{"Den vítězství", "05-08", year >= 2004},
		{"Den slovanských věrozvěstů Cyrila a Metoděje", "07-05", year >= 1990},
		{"Den upálení mistra Jana Husa", "07-06", year >= 1990},
		{"Den české státnosti", "09-28", year >= 2000},
		{"Vyhlášení samostatnosti ČSR; Schválení zákona o federaci", "10-28", year <= 1971},
		{"Den znárodnění", "10-28", year == 1972},
		{"Vyhlášení samostatnosti ČSR; Schválení zákona o federaci; Den znárodnění", "10-28", year >= 1973 && year <= 1974},
		{"Den vzniku samostatného československého státu", "10-28", year >= 1988},
		{"Den boje za svobodu a demokracii a Mezinárodní den studentstva", "11-17", year >= 2000},
		{"Štědrý den", "12-24", year >= 1990},
		{"1. svátek vánoční", "12-25", true},
		{"2. svátek vánoční", "12-26", true},
	}
	if year == 1991 {
		rules[4].md = "05-09"
	}
	items := []Holiday{}
	for _, r := range rules {
		if r.applies {
			items = append(items, makeHoliday(r.name, parseRuleDate(fmt.Sprintf("%d-%s", year, r.md)), National, ""))
		}
	}
	easter := Easter(year)
	items = append(items, makeHoliday("Velikonoční pondělí", easter.addDay(), National, ""))
	if year >= 2016 {
		items = append(items, makeHoliday("Velký pátek", easter.subDays(2), National, ""))
	}
	return items
}

//go:embed taiwan.json
var taiwanJSON []byte
var taiwanOfficial = func() map[int][][2]string {
	var value map[int][][2]string
	if err := json.Unmarshal(taiwanJSON, &value); err != nil {
		panic(err)
	}
	return value
}()

func (c taiwanRules) allHolidays(year int) []Holiday {
	items := []Holiday{}
	if official, ok := taiwanOfficial[year]; ok {
		for _, h := range official {
			kind := National
			if slices.Contains([]string{"補假", "調整放假", "放假"}, h[1]) || (year < 2026 && h[1] == "小年夜") {
				kind = Observed
			}
			items = append(items, makeHoliday(h[1], parseRuleDate(fmt.Sprintf("%d-%s", year, h[0])), kind, ""))
		}
		return items
	}
	for _, r := range []struct{ name, md string }{{"元旦", "01-01"}, {"228和平紀念日", "02-28"}, {"兒童節", "04-04"}, {"雙十國慶", "10-10"}} {
		items = append(items, makeHoliday(r.name, parseRuleDate(fmt.Sprintf("%d-%s", year, r.md)), National, ""))
	}
	for _, r := range []struct{ name, md string }{{"農曆春節-正月初一", "01-01"}, {"農曆春節-正月初二", "01-02"}, {"農曆春節-正月初三", "01-03"}, {"端午節", "05-05"}, {"中秋節", "08-15"}} {
		items = append(items, makeHoliday(r.name, c.chineseToGregorianDate(r.md, year), National, ""))
	}
	return items
}

//go:embed nepal.json
var nepalJSON []byte
var nepalHolidays = func() map[int][]Holiday {
	var value map[int][]Holiday
	if err := json.Unmarshal(nepalJSON, &value); err != nil {
		panic(err)
	}
	return value
}()

func (c nepalRules) allHolidays(year int) []Holiday {
	if items, ok := nepalHolidays[year]; ok {
		return slices.Clone(items)
	}
	return []Holiday{makeHoliday("International Labor Day", ruleDate(year, 5, 1), National, ""), makeHoliday("Christmas", ruleDate(year, 12, 25), National, "")}
}

func (c turkmenistanRules) allHolidays(year int) []Holiday {
	items := []Holiday{}
	for _, r := range []struct{ name, md string }{{"Täze ýyl", "01-01"}, {"Halkara zenanlar güni", "03-08"}, {"Milli bahar baýramy 1-nji güni", "03-21"}, {"Milli bahar baýramy 2-nji güni", "03-22"}, {"Türkmenistanyň Konstitusiýasynyň we Türkmenistanyň Döwlet baýdagynyň güni", "05-18"}, {"Türkmenistanyň Garaşsyzlyk güni", "09-27"}, {"Hatyra güni", "10-06"}, {"Halkara Bitaraplyk güni", "12-12"}} {
		items = append(items, makeHoliday(r.name, parseRuleDate(fmt.Sprintf("%d-%s", year, r.md)), National, ""))
	}
	for _, r := range []struct{ name, md string }{{"Oraza baýramy", "10-01"}, {"Gurban baýramy 1-nji güni", "12-10"}, {"Gurban baýramy 2-nji güni", "12-11"}, {"Gurban baýramy 3-nji güni", "12-12"}} {
		items = append(items, makeHoliday(r.name, c.islamicToGregorianDate(r.md, year), National, ""))
	}
	return items
}

func (c moroccoRules) allHolidays(year int) []Holiday {
	items := []Holiday{}
	for _, r := range []struct{ name, md string }{{"New Year's Day", "01-01"}, {"Proclamation of Independence Day", "01-11"}, {"Amazigh New Year (ⵉⴹ ⵏ ⵢⵉⵏⵏⴰⵢⵔ)", "01-14"}, {"Labour Day", "05-01"}, {"Throne Day", "07-30"}, {"Oued Ed-Dahab Day", "08-14"}, {"Revolution Day", "08-20"}, {"Youth Day", "08-21"}, {"Green March", "11-06"}, {"Independence Day", "11-18"}} {
		items = append(items, makeHoliday(r.name, parseRuleDate(fmt.Sprintf("%d-%s", year, r.md)), National, ""))
	}
	if year >= 2026 {
		items = append(items, makeHoliday("Unity Day", ruleDate(year, 10, 31), National, ""))
	}
	for _, r := range []struct {
		name       string
		month, day int
	}{{"Islamic New Year", 1, 1}, {"Birthday of the Prophet Muhammad", 3, 12}, {"Birthday of the Prophet Muhammad 2", 3, 13}, {"Eid al-Fitr", 10, 1}, {"Eid al-Fitr 2", 10, 2}, {"Eid al-Adha", 12, 10}, {"Eid al-Adha 2", 12, 11}} {
		var date Date
		switch {
		case year == 2023 && r.month == 3:
			date = ruleDate(year, 9, r.day+16)
		case year == 2024 && r.month == 1:
			date = ruleDate(year, 7, 7)
		case year == 2026 && r.month == 3:
			date = ruleDate(year, 8, r.day+13)
		default:
			hijri := 1444 + year - 2022
			date = islamicDate(hijri, r.month, r.day)
			for date.Year() != year {
				date = islamicDate(hijri, r.month, r.day)
				hijri--
				if date.Year() < 1976 {
					panic(ruleFailure{ErrUnsupportedYear})
				}
			}
		}
		items = append(items, makeHoliday(r.name, date, National, ""))
	}
	return items
}

func (c hongKongRules) allHolidays(year int) []Holiday {
	items := []Holiday{}
	day := int(math.Floor(float64(year-2000)*0.2422+4.81)) - int(math.Floor(float64(year-2000)/4))
	for _, r := range []struct {
		name       string
		month, day int
	}{{"一月一日", 1, 1}, {"清明節", 4, day}, {"勞動節", 5, 1}, {"香港特別行政區成立紀念日", 7, 1}, {"國慶日", 10, 1}, {"聖誕節", 12, 25}, {"聖誕節後第一個周日", 12, 26}} {
		items = append(items, makeHoliday(r.name, ruleDate(year, r.month, r.day), National, ""))
	}
	for _, r := range []struct{ name, md string }{{"農曆年初一", "01-01"}, {"農曆年初二", "01-02"}, {"農曆年初三", "01-03"}, {"佛誕", "04-08"}, {"端午節", "05-05"}, {"中秋節翌日", "08-16"}, {"重陽節", "09-09"}} {
		items = append(items, makeHoliday(r.name, c.chineseToGregorianDate(r.md, year), National, ""))
	}
	easter := Easter(year)
	items = append(items, makeHoliday("耶穌受難節", easter.subDays(2), National, ""), makeHoliday("耶穌受難節翌日", easter.subDay(), National, ""), makeHoliday("復活節星期一", easter.addDay(), National, ""))
	slices.SortStableFunc(items, func(a, b Holiday) int { return a.Date.Compare(b.Date.Time) })
	occupied := map[Date]bool{}
	for _, h := range items {
		occupied[h.Date] = true
	}
	for i, h := range items {
		if !h.Date.isSunday() {
			continue
		}
		date := h.Date.addDay()
		for occupied[date] {
			date = date.addDay()
		}
		occupied[date] = true
		name := h.Name
		if start, ok := map[string]int{"農曆年初一": 1, "農曆年初二": 2, "農曆年初三": 3}[name]; ok {
			name = "農曆年初" + map[int]string{1: "一", 2: "二", 3: "三", 4: "四"}[start+daysBetween(h.Date, date)]
		} else if name == "聖誕節" {
			name = "聖誕節後第二個周日"
		} else if name != "聖誕節後第一個周日" && !strings.Contains(name, "翌日") {
			name += "翌日"
		}
		items[i] = makeHoliday(name, date, Observed, "")
	}
	return items
}
