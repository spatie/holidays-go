package holidays

import (
	"fmt"
)

type saudiArabiaRules struct{ ruleContext }

func (c saudiArabiaRules) eidAlFitrDates() dateTable {

	return dateTable{2020: []string{"05-23"},
		2021: []string{"05-12"},
		2022: []string{"05-01"},
		2023: []string{"04-21"},
		2024: []string{"04-09"},
		2025: []string{"03-30"},
		2026: []string{"03-19"},
		2027: []string{"03-09"},
		2028: []string{"02-26"},
		2029: []string{"02-14"},
		2030: []string{"02-03"},
		2031: []string{"01-24"},
		2032: []string{"01-14"},
		2033: []string{"01-02",
			"12-22"},
		2034: []string{"12-11"},
		2035: []string{"11-30"},
		2036: []string{"11-19"},
		2037: []string{"11-08"}}
}
func (c saudiArabiaRules) arafatDates() dateTable {

	return dateTable{2020: []string{"07-30"},
		2021: []string{"07-19"},
		2022: []string{"07-08"},
		2023: []string{"06-27"},
		2024: []string{"06-15"},
		2025: []string{"06-05"},
		2026: []string{"05-26"},
		2027: []string{"05-15"},
		2028: []string{"05-04"},
		2029: []string{"04-23"},
		2030: []string{"04-12"},
		2031: []string{"04-01"},
		2032: []string{"03-21"},
		2033: []string{"03-11"},
		2034: []string{"02-28"},
		2035: []string{"02-18"},
		2036: []string{"02-07"},
		2037: []string{"01-26"}}
}
func (c saudiArabiaRules) eidAlAdhaDates() dateTable {

	return dateTable{2020: []string{"07-31"},
		2021: []string{"07-20"},
		2022: []string{"07-09"},
		2023: []string{"06-28"},
		2024: []string{"06-16"},
		2025: []string{"06-06"},
		2026: []string{"05-27"},
		2027: []string{"05-16"},
		2028: []string{"05-05"},
		2029: []string{"04-24"},
		2030: []string{"04-13"},
		2031: []string{"04-02"},
		2032: []string{"03-22"},
		2033: []string{"03-12"},
		2034: []string{"03-01"},
		2035: []string{"02-19"},
		2036: []string{"02-08"},
		2037: []string{"01-27"}}
}
func (c saudiArabiaRules) allHolidays(year int) []Holiday {
	var newHolidays []Holiday

	newHolidays = []Holiday{}
	if year >= 2022 {
		newHolidays = append(newHolidays, makeHoliday("Founding Day", parseRuleDate(fmt.Sprint(year, "-02-22")), National, ""))
	}
	return concat([]Holiday{makeHoliday("National Day", parseRuleDate(fmt.Sprint(year, "-09-23")), National, "")}, newHolidays, c.islamicHolidays(year))
}
func (c saudiArabiaRules) islamicHolidays(year int) []Holiday {
	var holidays []Holiday

	holidays = []Holiday{makeHoliday("Arafat Day", c.arafat(year), Religious, "")}
	for _, period := range c.eidAlFitr(year, 4) {
		holidays = concat(holidays, convertPeriods("Eid al-Fitr Holiday", year, period, Religious, "Day", "", false))
	}
	for _, period := range c.eidAlAdha(year, 3) {
		holidays = concat(holidays, convertPeriods("Eid al-Adha Holiday", year, period, Religious, "Day", "", false))
	}
	return holidays
}
func (c saudiArabiaRules) eidAlFitr(year int, total ...int) [][]Date {
	days := 3
	if len(total) > 0 {
		days = total[0]
	}
	return multiDay(c.eidAlFitrDates(), year, days)
}
func (c saudiArabiaRules) eidAlAdha(year int, total ...int) [][]Date {
	days := 4
	if len(total) > 0 {
		days = total[0]
	}
	return multiDay(c.eidAlAdhaDates(), year, days)
}
func (c saudiArabiaRules) arafat(year int) Date { return c.getSingleDayHoliday(c.arafatDates(), year) }
