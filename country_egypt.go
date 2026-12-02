package holidays

import (
	"fmt"
)

type egyptRules struct{ ruleContext }

func (c egyptRules) eidAlFitrDates() dateTable {

	return dateTable{2005: []string{"11-04"},
		2006: []string{"10-24"},
		2007: []string{"10-13"},
		2008: []string{"10-02"},
		2009: []string{"09-21"},
		2010: []string{"09-10"},
		2011: []string{"08-30"},
		2012: []string{"08-19"},
		2013: []string{"08-08"},
		2014: []string{"07-28"},
		2015: []string{"07-17"},
		2016: []string{"07-07"},
		2017: []string{"06-26"},
		2018: []string{"06-15"},
		2019: []string{"06-05"},
		2020: []string{"05-24"},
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
func (c egyptRules) arafatDates() dateTable {

	return dateTable{2005: []string{"01-21"},
		2006: []string{"01-10"},
		2007: []string{"01-01"},
		2008: []string{"12-09"},
		2009: []string{"11-26"},
		2010: []string{"11-15"},
		2011: []string{"11-05"},
		2012: []string{"10-25"},
		2013: []string{"10-15"},
		2014: []string{"10-04"},
		2015: []string{"09-23"},
		2016: []string{"09-11"},
		2017: []string{"08-31"},
		2018: []string{"08-20"},
		2019: []string{"08-10"},
		2020: []string{"07-30"},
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
func (c egyptRules) eidAlAdhaDates() dateTable {

	return dateTable{2005: []string{"01-22"},
		2006: []string{"01-11"},
		2007: []string{"01-02"},
		2008: []string{"12-10"},
		2009: []string{"11-27"},
		2010: []string{"11-16"},
		2011: []string{"11-06"},
		2012: []string{"10-26"},
		2013: []string{"10-16"},
		2014: []string{"10-05"},
		2015: []string{"09-24"},
		2016: []string{"09-12"},
		2017: []string{"08-31"},
		2018: []string{"08-21"},
		2019: []string{"08-11"},
		2020: []string{"07-31"},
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
func (c egyptRules) islamicNewYearDates() dateTable {

	return dateTable{2005: []string{"02-10"},
		2006: []string{"01-31"},
		2007: []string{"01-20"},
		2008: []string{"01-10"},
		2009: []string{"12-18"},
		2010: []string{"12-07"},
		2011: []string{"11-27"},
		2012: []string{"11-15"},
		2013: []string{"11-05"},
		2014: []string{"10-25"},
		2015: []string{"10-14"},
		2016: []string{"10-03"},
		2017: []string{"09-22"},
		2018: []string{"09-11"},
		2019: []string{"08-31"},
		2020: []string{"08-20"},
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
func (c egyptRules) ashuraDates() dateTable {

	return dateTable{2005: []string{"02-19"},
		2006: []string{"02-09"},
		2007: []string{"01-29"},
		2008: []string{"01-19"},
		2009: []string{"12-27"},
		2010: []string{"12-16"},
		2011: []string{"12-06"},
		2012: []string{"11-25"},
		2013: []string{"11-15"},
		2014: []string{"11-04"},
		2015: []string{"10-24"},
		2016: []string{"10-13"},
		2017: []string{"10-02"},
		2018: []string{"09-21"},
		2019: []string{"09-10"},
		2020: []string{"08-30"},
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
func (c egyptRules) prophetMuhammadBirthdayDates() dateTable {

	return dateTable{2005: []string{"04-21"},
		2006: []string{"04-11"},
		2007: []string{"03-31"},
		2008: []string{"03-20"},
		2009: []string{"03-09"},
		2010: []string{"02-26"},
		2011: []string{"02-16"},
		2012: []string{"02-05"},
		2013: []string{"01-24"},
		2014: []string{"01-13"},
		2015: []string{"12-23"},
		2016: []string{"12-12"},
		2017: []string{"12-01"},
		2018: []string{"11-20"},
		2019: []string{"11-09"},
		2020: []string{"10-29"},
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
func (c egyptRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("New Year's Day", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Flooding of the Nile", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("March Equinox", parseRuleDate(fmt.Sprint(year, "-03-20")), National, ""),
		makeHoliday("June Solstice", parseRuleDate(fmt.Sprint(year, "-06-21")), National, ""),
		makeHoliday("Nayrouz", parseRuleDate(fmt.Sprint(year, "-09-11")), National, ""),
		makeHoliday("September Equinox", parseRuleDate(fmt.Sprint(year, "-09-22")), National, ""),
		makeHoliday("December Solstice", parseRuleDate(fmt.Sprint(year, "-12-21")), National, "")}, c.fixedHolidays(year), c.variableHolidays(year), c.islamicHolidays(year))
}
func (c egyptRules) variableHolidays(year int) []Holiday {
	var orthodoxEaster Date

	orthodoxEaster = c.orthodoxEaster(year)
	return []Holiday{makeHoliday("Coptic Good Friday", (orthodoxEaster).subDays(2), National, ""),
		makeHoliday("Coptic Holy Saturday", (orthodoxEaster).subDays(1), National, ""),
		makeHoliday("Coptic Easter Sunday", orthodoxEaster, National, "")}
}
func (c egyptRules) fixedHolidays(year int) []Holiday {
	var holidays []Holiday

	var adjustedHolidays []Holiday

	holidays = []Holiday{makeHoliday("Coptic Christmas Day", parseRuleDate(fmt.Sprint(year, "-01-07")), National, ""),
		makeHoliday("Revolution Day 2011", parseRuleDate(fmt.Sprint(year, "-01-25")), National, ""),
		makeHoliday("Sinai Liberation Day", parseRuleDate(fmt.Sprint(year, "-04-25")), National, ""),
		makeHoliday("Labour Day", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("June 30 Revolution Day", parseRuleDate(fmt.Sprint(year, "-06-30")), National, ""),
		makeHoliday("Revolution Day", parseRuleDate(fmt.Sprint(year, "-07-23")), National, ""),
		makeHoliday("Armed Forces Day", parseRuleDate(fmt.Sprint(year, "-10-06")), National, ""),
		makeHoliday("Spring Festival", (c.orthodoxEaster(year)).addDay(), National, "")}
	adjustedHolidays = []Holiday{}
	for _, holiday := range holidays {
		adjustedHolidays = concat(adjustedHolidays, c.adjustForWeekend(holiday))
	}
	return adjustedHolidays
}
func (c egyptRules) islamicHolidays(year int) []Holiday {
	var eidAlFitr [][]Date

	var eidAlAdha [][]Date

	var ashura [][]Date

	if year < 2005 {
		panic(ruleFailure{ErrUnsupportedYear})
	}
	eidAlFitr = c.eidAlFitr(year)
	eidAlAdha = c.eidAlAdha(year)
	ashura = c.ashura(year, 1)
	return concat([]Holiday{makeHoliday("Arafat Day", c.arafat(year), Religious, ""),
		makeHoliday("Islamic New Year", c.islamicNewYear(year), Religious, ""),
		makeHoliday("Birthday of the Prophet Muhammad", c.prophetMuhammadBirthday(year), Religious, "")}, convertPeriods("Eid al-Adha", year, eidAlAdha[0], Religious, "Day", "", false), convertPeriods("Eid al-Fitr", year, eidAlFitr[0], Religious, "Day", "", false), convertPeriods("Ashura", year, ashura[0], Religious, "Day", "", false))
}
func (c egyptRules) adjustForWeekend(holiday Holiday) []Holiday {
	var adjustedHolidays []Holiday

	var date Date

	adjustedHolidays = []Holiday{}
	date = holiday.Date
	if (date).isFriday() || (date).isSaturday() {
		adjustedHolidays = append(adjustedHolidays, holiday)
		adjustedHolidays = append(adjustedHolidays, makeHoliday(fmt.Sprint("Day off for ", holiday.Name), (date).next(0), National, ""))
	} else {
		if (date).isSunday() || (date).isThursday() {
			adjustedHolidays = append(adjustedHolidays, holiday)
		} else {
			adjustedHolidays = append(adjustedHolidays, holiday)
			adjustedHolidays = append(adjustedHolidays, makeHoliday(fmt.Sprint("Day off for ", holiday.Name), (date).next(4), National, ""))
		}
	}
	return adjustedHolidays
}
func (c egyptRules) eidAlFitr(year int, total ...int) [][]Date {
	days := 3
	if len(total) > 0 {
		days = total[0]
	}
	return multiDay(c.eidAlFitrDates(), year, days)
}
func (c egyptRules) eidAlAdha(year int, total ...int) [][]Date {
	days := 4
	if len(total) > 0 {
		days = total[0]
	}
	return multiDay(c.eidAlAdhaDates(), year, days)
}
func (c egyptRules) ashura(year int, total ...int) [][]Date {
	days := 2
	if len(total) > 0 {
		days = total[0]
	}
	return multiDay(c.ashuraDates(), year, days)
}
func (c egyptRules) arafat(year int) Date { return c.getSingleDayHoliday(c.arafatDates(), year) }
func (c egyptRules) islamicNewYear(year int) Date {
	return c.getSingleDayHoliday(c.islamicNewYearDates(), year)
}
func (c egyptRules) prophetMuhammadBirthday(year int) Date {
	return c.getSingleDayHoliday(c.prophetMuhammadBirthdayDates(), year)
}
