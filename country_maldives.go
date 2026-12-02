package holidays

import (
	"fmt"
)

type maldivesRules struct{ ruleContext }

func (c maldivesRules) eidAlFitrDates() dateTable {

	return dateTable{2020: []string{"05-24"},
		2021: []string{"05-13"},
		2022: []string{"05-02"},
		2023: []string{"04-20"},
		2024: []string{"04-10"},
		2025: []string{"03-31"},
		2026: []string{"03-21"},
		2027: []string{"03-10"},
		2028: []string{"02-27"},
		2029: []string{"02-15"},
		2030: []string{"02-04"},
		2031: []string{"01-25"},
		2032: []string{"01-15"},
		2033: []string{"01-03"},
		2034: []string{"12-13"},
		2035: []string{"12-02"},
		2036: []string{"11-20"},
		2037: []string{"11-09"}}
}
func (c maldivesRules) arafatDates() dateTable {

	return dateTable{2020: []string{"07-30"},
		2021: []string{"07-19"},
		2022: []string{"07-09"},
		2023: []string{"06-27"},
		2024: []string{"06-16"},
		2025: []string{"06-06"},
		2026: []string{"05-26"},
		2027: []string{"05-16"},
		2028: []string{"05-05"},
		2029: []string{"04-24"},
		2030: []string{"04-13"},
		2031: []string{"04-02"},
		2032: []string{"03-21"},
		2033: []string{"03-11"},
		2034: []string{"03-01"},
		2035: []string{"02-18"},
		2036: []string{"02-07"},
		2037: []string{"01-26"}}
}
func (c maldivesRules) eidAlAdhaDates() dateTable {

	return dateTable{2020: []string{"07-31"},
		2021: []string{"07-20"},
		2022: []string{"07-09"},
		2023: []string{"06-28"},
		2024: []string{"06-17"},
		2025: []string{"06-07"},
		2026: []string{"05-27"},
		2027: []string{"05-17"},
		2028: []string{"05-06"},
		2029: []string{"04-25"},
		2030: []string{"04-14"},
		2031: []string{"04-03"},
		2032: []string{"03-22"},
		2033: []string{"03-12"},
		2034: []string{"03-02"},
		2035: []string{"02-19"},
		2036: []string{"02-08"},
		2037: []string{"01-27"}}
}
func (c maldivesRules) islamicNewYearDates() dateTable {

	return dateTable{2020: []string{"08-20"},
		2021: []string{"08-09"},
		2022: []string{"07-30"},
		2023: []string{"07-19"},
		2024: []string{"07-08"},
		2025: []string{"06-06"},
		2026: []string{"06-17"},
		2027: []string{"06-07"},
		2028: []string{"05-26"},
		2029: []string{"05-15"},
		2030: []string{"05-05"},
		2031: []string{"04-24"},
		2032: []string{"04-12"},
		2033: []string{"04-01"},
		2034: []string{"03-22"},
		2035: []string{"03-12"},
		2036: []string{"02-29"},
		2037: []string{"02-17"}}
}
func (c maldivesRules) ashuraDates() dateTable {

	return dateTable{2020: []string{"08-30"},
		2021: []string{"08-19"},
		2022: []string{"08-08"},
		2023: []string{"07-28"},
		2024: []string{"07-17"},
		2025: []string{"07-07"},
		2026: []string{"06-26"},
		2027: []string{"06-15"},
		2028: []string{"06-04"},
		2029: []string{"05-24"},
		2030: []string{"05-13"},
		2031: []string{"05-02"},
		2032: []string{"04-20"},
		2033: []string{"04-10"},
		2034: []string{"03-30"},
		2035: []string{"03-19"},
		2036: []string{"03-08"},
		2037: []string{"02-25"}}
}
func (c maldivesRules) prophetMuhammadBirthdayDates() dateTable {

	return dateTable{2020: []string{"10-29"},
		2021: []string{"10-21"},
		2022: []string{"10-08"},
		2023: []string{"09-28"},
		2024: []string{"09-16"},
		2025: []string{"09-06"},
		2026: []string{"08-26"},
		2027: []string{"08-15"},
		2028: []string{"08-04"},
		2029: []string{"07-25"},
		2030: []string{"07-14"},
		2031: []string{"07-03"},
		2032: []string{"06-21"},
		2033: []string{"06-10"},
		2034: []string{"05-31"},
		2035: []string{"05-21"},
		2036: []string{"05-09"},
		2037: []string{"04-29"}}
}
func (c maldivesRules) allHolidays(year int) []Holiday {
	var holidays []Holiday

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("New Year's Day", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""))
	holidays = append(holidays, makeHoliday("Independence Day", parseRuleDate(fmt.Sprint(year, "-07-26")), National, ""))
	holidays = append(holidays, makeHoliday("Victory Day", parseRuleDate(fmt.Sprint(year, "-11-03")), National, ""))
	holidays = append(holidays, makeHoliday("Republic Day", parseRuleDate(fmt.Sprint(year, "-11-11")), National, ""))
	if year >= 2015 {
		holidays = append(holidays, makeHoliday("National Day", parseRuleDate(fmt.Sprint(year, "-01-24")), National, ""))
	}
	return concat(holidays, c.islamicHolidays(year))
}
func (c maldivesRules) islamicHolidays(year int) []Holiday {
	var eidAlFitr [][]Date

	var eidAlAdha [][]Date

	var holidays []Holiday

	eidAlFitr = c.eidAlFitr(year)
	eidAlAdha = c.eidAlAdha(year)
	holidays = concat(convertPeriods("Eid al-Adha", year, eidAlAdha[0], Religious, "Day", "", true), convertPeriods("Eid al-Fitr", year, eidAlFitr[0], Religious, "Day", "", true))
	if len(eidAlAdha) > 1 {
		holidays = concat(holidays, convertPeriods("2. Eid al-Adha", year, eidAlAdha[1], Religious, "Day", "", true))
	}
	if len(eidAlFitr) > 1 {
		holidays = concat(holidays, convertPeriods("2. Eid al-Fitr", year, eidAlFitr[1], Religious, "Day", "", true))
	}
	return holidays
}
func (c maldivesRules) eidAlFitr(year int, total ...int) [][]Date {
	days := 3
	if len(total) > 0 {
		days = total[0]
	}
	return multiDay(c.eidAlFitrDates(), year, days)
}
func (c maldivesRules) eidAlAdha(year int, total ...int) [][]Date {
	days := 4
	if len(total) > 0 {
		days = total[0]
	}
	return multiDay(c.eidAlAdhaDates(), year, days)
}
