package holidays

import (
	"fmt"
)

type singaporeRules struct{ ruleContext }

func (c singaporeRules) chineseNewYearDates() dateTable {

	return dateTable{2020: []string{"01-25"},
		2021: []string{"02-12"},
		2022: []string{"02-01"},
		2023: []string{"01-22"},
		2024: []string{"02-10"},
		2025: []string{"01-29"},
		2026: []string{"02-17"},
		2027: []string{"02-06"}}
}
func (c singaporeRules) hariRayaPuasaDates() dateTable {

	return dateTable{2020: []string{"05-24"},
		2021: []string{"05-13"},
		2022: []string{"05-03"},
		2023: []string{"04-22"},
		2024: []string{"04-10"},
		2025: []string{"03-31"},
		2026: []string{"03-21"},
		2027: []string{"03-10"}}
}
func (c singaporeRules) hariRayaHajiDates() dateTable {

	return dateTable{2020: []string{"07-31"},
		2021: []string{"07-20"},
		2022: []string{"07-10"},
		2023: []string{"06-29"},
		2024: []string{"06-17"},
		2025: []string{"06-07"},
		2026: []string{"05-27"},
		2027: []string{"05-17"}}
}
func (c singaporeRules) vesakDayDates() dateTable {

	return dateTable{2020: []string{"05-07"},
		2021: []string{"05-26"},
		2022: []string{"05-15"},
		2023: []string{"06-02"},
		2024: []string{"05-22"},
		2025: []string{"05-12"},
		2026: []string{"05-31"},
		2027: []string{"05-20"}}
}
func (c singaporeRules) deepavaliDates() dateTable {

	return dateTable{2020: []string{"11-14"},
		2021: []string{"11-04"},
		2022: []string{"10-24"},
		2023: []string{"11-12"},
		2024: []string{"10-31"},
		2025: []string{"10-20"},
		2026: []string{"11-08"},
		2027: []string{"10-28"}}
}
func (c singaporeRules) allHolidays(year int) []Holiday {
	var chineseNewYear Date

	var holidays []Holiday

	chineseNewYear = c.getSingleDayHoliday(c.chineseNewYearDates(), year)
	holidays = []Holiday{makeHoliday("New Year's Day", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Chinese New Year", chineseNewYear, National, ""),
		makeHoliday("Chinese New Year Day 2", (chineseNewYear).addDay(), National, ""),
		makeHoliday("Good Friday", (c.easter(year)).subDays(2), Religious, ""),
		makeHoliday("Hari Raya Puasa", c.getSingleDayHoliday(c.hariRayaPuasaDates(), year), Religious, ""),
		makeHoliday("Labour Day", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Vesak Day", c.getSingleDayHoliday(c.vesakDayDates(), year), Religious, ""),
		makeHoliday("Hari Raya Haji", c.getSingleDayHoliday(c.hariRayaHajiDates(), year), Religious, ""),
		makeHoliday("National Day", parseRuleDate(fmt.Sprint(year, "-08-09")), National, ""),
		makeHoliday("Deepavali", c.getSingleDayHoliday(c.deepavaliDates(), year), Religious, ""),
		makeHoliday("Christmas Day", parseRuleDate(fmt.Sprint(year, "-12-25")), Religious, "")}
	return concat(holidays, c.observedHolidays(holidays))
}
func (c singaporeRules) observedHolidays(holidays []Holiday) []Holiday {
	var occupiedDates []string

	var observedHolidays []Holiday

	var observedDate Date

	occupiedDates = mapSlice(holidays, func(holiday Holiday) string { return (holiday.Date).toDateString() })
	observedHolidays = []Holiday{}
	for _, holiday := range holidays {
		if !((holiday.Date).isSunday()) {
			continue
		}
		observedDate = (holiday.Date).addDay()
		for contains(occupiedDates, (observedDate).toDateString()) {
			observedDate = (observedDate).addDay()
		}
		occupiedDates = append(occupiedDates, (observedDate).toDateString())
		observedHolidays = append(observedHolidays, makeHoliday(fmt.Sprint(holiday.Name, " (observed)"), observedDate, Observed, ""))
	}
	return observedHolidays
}
