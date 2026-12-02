package holidays

import (
	"fmt"
)

type uzbekistanRules struct{ ruleContext }

var uzbekistanramadanHolidays = dateTable{1991: []string{"04-16"},
	1992: []string{"04-04"},
	1993: []string{"03-25"},
	1994: []string{"03-14"},
	1995: []string{"03-03"},
	1996: []string{"02-21"},
	1997: []string{"02-09"},
	1998: []string{"01-30"},
	1999: []string{"01-19"},
	2000: []string{"01-08",
		"12-28"},
	2001: []string{"12-17"},
	2002: []string{"12-06"},
	2003: []string{"11-26"},
	2004: []string{"11-14"},
	2005: []string{"11-04"},
	2006: []string{"10-24"},
	2007: []string{"10-13"},
	2008: []string{"10-02"},
	2009: []string{"09-21"},
	2010: []string{"09-10"},
	2011: []string{"08-31"},
	2012: []string{"08-19"},
	2013: []string{"08-08"},
	2014: []string{"07-29"},
	2015: []string{"07-18"},
	2016: []string{"07-07"},
	2017: []string{"06-26"},
	2018: []string{"06-15"},
	2019: []string{"06-04"},
	2020: []string{"05-24"},
	2021: []string{"05-13"},
	2022: []string{"05-02"},
	2023: []string{"04-21"},
	2024: []string{"04-10"},
	2025: []string{"03-31"},
	2026: []string{"03-20"},
	2027: []string{"03-10"},
	2028: []string{"02-27"},
	2029: []string{"02-15"},
	2030: []string{"02-05"},
	2031: []string{"01-25"},
	2032: []string{"01-14"},
	2033: []string{"01-03",
		"12-23"},
	2034: []string{"12-12"},
	2035: []string{"12-02"},
	2036: []string{"11-20"},
	2037: []string{"11-10"}}
var uzbekistansacrificeHolidays = dateTable{1991: []string{"06-23"},
	1992: []string{"06-11"},
	1993: []string{"06-01"},
	1994: []string{"05-21"},
	1995: []string{"05-10"},
	1996: []string{"04-29"},
	1997: []string{"04-18"},
	1998: []string{"04-08"},
	1999: []string{"03-28"},
	2000: []string{"03-16"},
	2001: []string{"03-06"},
	2002: []string{"02-23"},
	2003: []string{"02-12"},
	2004: []string{"02-02"},
	2005: []string{"01-21"},
	2006: []string{"01-10",
		"12-31"},
	2007: []string{"12-20"},
	2008: []string{"12-09"},
	2009: []string{"11-28"},
	2010: []string{"11-17"},
	2011: []string{"11-07"},
	2012: []string{"10-26"},
	2013: []string{"10-15"},
	2014: []string{"10-05"},
	2015: []string{"09-24"},
	2016: []string{"09-13"},
	2017: []string{"09-02"},
	2018: []string{"08-22"},
	2019: []string{"08-11"},
	2020: []string{"07-31"},
	2021: []string{"07-20"},
	2022: []string{"07-09"},
	2023: []string{"06-28"},
	2024: []string{"06-17"},
	2025: []string{"06-07"},
	2026: []string{"05-27"},
	2027: []string{"05-17"},
	2028: []string{"05-05"},
	2029: []string{"04-24"},
	2030: []string{"04-14"},
	2031: []string{"04-03"},
	2032: []string{"03-22"},
	2033: []string{"03-12"},
	2034: []string{"03-01"},
	2035: []string{"02-18"},
	2036: []string{"02-08"},
	2037: []string{"01-27"}}

func (c uzbekistanRules) allHolidays(year int) []Holiday {

	if year < 1991 {
		return []Holiday{}
	}
	return concat([]Holiday{makeHoliday("Yangi yil", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Xalqaro xotin-qizlar kuni", parseRuleDate(fmt.Sprint(year, "-03-08")), National, ""),
		makeHoliday("Navro'z", parseRuleDate(fmt.Sprint(year, "-03-21")), National, ""),
		makeHoliday("Xotira va qadrlash kuni", parseRuleDate(fmt.Sprint(year, "-05-09")), National, ""),
		makeHoliday("Mustaqillik kuni", parseRuleDate(fmt.Sprint(year, "-09-01")), National, ""),
		makeHoliday("Ustoz va murabbiylar kuni", parseRuleDate(fmt.Sprint(year, "-10-01")), National, ""),
		makeHoliday("Konstitutsiya kuni", parseRuleDate(fmt.Sprint(year, "-12-08")), National, "")}, c.variableHolidays(year))
}
func (c uzbekistanRules) variableHolidays(year int) []Holiday {
	var holidays []Holiday

	var prefix string

	holidays = []Holiday{}
	if func() bool { _, ok := uzbekistanramadanHolidays[year]; return ok }() {
		for key, holiday := range uzbekistanramadanHolidays[year] {
			prefix = func() string {
				if key == 0 {
					return ""
				}
				return fmt.Sprint(" ", (key + 1))
			}()
			holidays = append(holidays, makeHoliday(fmt.Sprint("Ramazon Hayiti", prefix), parseRuleDate(fmt.Sprint(year, "-", holiday)), National, ""))
		}
	}
	if func() bool { _, ok := uzbekistansacrificeHolidays[year]; return ok }() {
		for key, holiday := range uzbekistansacrificeHolidays[year] {
			prefix = func() string {
				if key == 0 {
					return ""
				}
				return fmt.Sprint(" ", (key + 1))
			}()
			holidays = append(holidays, makeHoliday(fmt.Sprint("Qurbon Hayiti", prefix), parseRuleDate(fmt.Sprint(year, "-", holiday)), National, ""))
		}
	}
	return holidays
}
