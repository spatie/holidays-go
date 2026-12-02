package holidays

import (
	"fmt"
)

type turkeyRules struct{ ruleContext }

func (c turkeyRules) eidAlFitrDates() dateTable {

	return dateTable{1970: []string{"12-01"},
		1971: []string{"11-20"},
		1972: []string{"11-08"},
		1973: []string{"10-28"},
		1974: []string{"10-17"},
		1975: []string{"10-06"},
		1976: []string{"09-25"},
		1977: []string{"09-15"},
		1978: []string{"09-04"},
		1979: []string{"08-24"},
		1980: []string{"08-12"},
		1981: []string{"08-01"},
		1982: []string{"07-22"},
		1983: []string{"07-12"},
		1984: []string{"06-30"},
		1985: []string{"06-20"},
		1986: []string{"06-09"},
		1987: []string{"05-29"},
		1988: []string{"05-17"},
		1989: []string{"05-06"},
		1990: []string{"04-26"},
		1991: []string{"04-16"},
		1992: []string{"04-04"},
		1993: []string{"03-24"},
		1994: []string{"03-13"},
		1995: []string{"03-03"},
		1996: []string{"02-20"},
		1997: []string{"02-09"},
		1998: []string{"01-29"},
		1999: []string{"01-19"},
		2000: []string{"01-08",
			"12-27"},
		2001: []string{"12-16"},
		2002: []string{"12-05"},
		2003: []string{"11-25"},
		2004: []string{"11-14"},
		2005: []string{"11-03"},
		2006: []string{"10-23"},
		2007: []string{"10-12"},
		2008: []string{"09-30"},
		2009: []string{"09-20"},
		2010: []string{"09-09"},
		2011: []string{"08-30"},
		2012: []string{"08-19"},
		2013: []string{"08-08"},
		2014: []string{"07-28"},
		2015: []string{"07-17"},
		2016: []string{"07-05"},
		2017: []string{"06-25"},
		2018: []string{"06-15"},
		2019: []string{"06-04"},
		2020: []string{"05-24"},
		2021: []string{"05-13"},
		2022: []string{"05-02"},
		2023: []string{"04-21"},
		2024: []string{"04-10"},
		2025: []string{"03-30"},
		2026: []string{"03-20"},
		2027: []string{"03-09"},
		2028: []string{"02-26"},
		2029: []string{"02-14"},
		2030: []string{"02-04"},
		2031: []string{"01-24"},
		2032: []string{"01-14"},
		2033: []string{"01-02",
			"12-23"},
		2034: []string{"12-12"},
		2035: []string{"12-01"},
		2036: []string{"11-19"},
		2037: []string{"11-09"}}
}
func (c turkeyRules) eidAlAdhaDates() dateTable {

	return dateTable{1970: []string{"02-17"},
		1971: []string{"02-06"},
		1972: []string{"01-27"},
		1973: []string{"01-15"},
		1974: []string{"01-04",
			"12-24"},
		1975: []string{"12-13"},
		1976: []string{"12-02"},
		1977: []string{"11-22"},
		1978: []string{"11-11"},
		1979: []string{"10-31"},
		1980: []string{"10-19"},
		1981: []string{"10-08"},
		1982: []string{"09-27"},
		1983: []string{"09-17"},
		1984: []string{"09-06"},
		1985: []string{"08-26"},
		1986: []string{"08-16"},
		1987: []string{"08-05"},
		1988: []string{"07-24"},
		1989: []string{"07-13"},
		1990: []string{"07-03"},
		1991: []string{"06-23"},
		1992: []string{"06-11"},
		1993: []string{"06-01"},
		1994: []string{"05-21"},
		1995: []string{"05-10"},
		1996: []string{"04-28"},
		1997: []string{"04-18"},
		1998: []string{"04-07"},
		1999: []string{"03-28"},
		2000: []string{"03-16"},
		2001: []string{"03-05"},
		2002: []string{"02-22"},
		2003: []string{"02-11"},
		2004: []string{"02-01"},
		2005: []string{"01-20"},
		2006: []string{"01-10",
			"12-31"},
		2007: []string{"12-20"},
		2008: []string{"12-08"},
		2009: []string{"11-27"},
		2010: []string{"11-16"},
		2011: []string{"11-06"},
		2012: []string{"10-25"},
		2013: []string{"10-15"},
		2014: []string{"10-04"},
		2015: []string{"09-23"},
		2016: []string{"09-12"},
		2017: []string{"09-01"},
		2018: []string{"08-21"},
		2019: []string{"08-11"},
		2020: []string{"07-31"},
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
		2033: []string{"03-11"},
		2034: []string{"03-01"},
		2035: []string{"02-18"},
		2036: []string{"02-07"},
		2037: []string{"01-26"}}
}
func (c turkeyRules) allHolidays(year int) []Holiday {
	var newHolidays []Holiday

	newHolidays = []Holiday{}
	if year >= 2009 {
		newHolidays = append(newHolidays, makeHoliday("Labor and Solidarity Day", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""))
	}
	if year >= 2017 {
		newHolidays = append(newHolidays, makeHoliday("Democracy and National Unity Day", parseRuleDate(fmt.Sprint(year, "-07-15")), National, ""))
	}
	return concat([]Holiday{makeHoliday("New Year's Day", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("National Sovereignty and Children's Day", parseRuleDate(fmt.Sprint(year, "-04-23")), National, ""),
		makeHoliday("Commemoration of Atatürk, Youth and Sports Day", parseRuleDate(fmt.Sprint(year, "-05-19")), National, ""),
		makeHoliday("Victory Day", parseRuleDate(fmt.Sprint(year, "-08-30")), National, ""),
		makeHoliday("Republic Day Eve", parseRuleDate(fmt.Sprint(year, "-10-28")), National, ""),
		makeHoliday("Republic Day", parseRuleDate(fmt.Sprint(year, "-10-29")), National, "")}, newHolidays, c.islamicHolidays(year))
}
func (c turkeyRules) islamicHolidays(year int) []Holiday {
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
func (c turkeyRules) eidAlFitr(year int, total ...int) [][]Date {
	days := 3
	if len(total) > 0 {
		days = total[0]
	}
	return multiDay(c.eidAlFitrDates(), year, days)
}
func (c turkeyRules) eidAlAdha(year int, total ...int) [][]Date {
	days := 4
	if len(total) > 0 {
		days = total[0]
	}
	return multiDay(c.eidAlAdhaDates(), year, days)
}
