package holidays

import (
	"fmt"
)

type tanzaniaRules struct{ ruleContext }

func (c tanzaniaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("New Year's Day", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Labor Day", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Saba Saba Day", parseRuleDate(fmt.Sprint(year, "-07-07")), National, ""),
		makeHoliday("Farmers Day (Nane Nane Day)", parseRuleDate(fmt.Sprint(year, "-08-08")), National, ""),
		makeHoliday("Christmas Day", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Boxing Day", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c tanzaniaRules) variableHolidays(year int) []Holiday {
	var easter Date

	var holidays []Holiday

	easter = c.easter(year)
	holidays = []Holiday{makeHoliday("Easter Monday", (easter).addDay(), National, ""),
		makeHoliday("Good Friday", (easter).addDays(-(2)), National, "")}
	if year >= 1964 {
		holidays = append(holidays, makeHoliday("Zanzibar Revolutionary Day", parseRuleDate(fmt.Sprint(year, "-01-12")), National, ""))
	}
	if year >= 1973 {
		holidays = append(holidays, makeHoliday("Karume Day", parseRuleDate(fmt.Sprint(year, "-04-07")), National, ""))
	}
	if year >= 1964 {
		holidays = append(holidays, makeHoliday("Union Day", parseRuleDate(fmt.Sprint(year, "-04-26")), National, ""))
	}
	if year >= 2000 {
		holidays = append(holidays, makeHoliday("Nyerere Day", parseRuleDate(fmt.Sprint(year, "-10-14")), National, ""))
	}
	if year >= 1961 {
		holidays = append(holidays, makeHoliday("Independence Day", parseRuleDate(fmt.Sprint(year, "-12-09")), National, ""))
	}
	return holidays
}
