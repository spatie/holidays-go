package holidays

import (
	"fmt"
)

type netherlandsRules struct{ ruleContext }

func (c netherlandsRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Nieuwjaarsdag", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Eerste kerstdag", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Tweede kerstdag", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c netherlandsRules) variableHolidays(year int) []Holiday {
	var koningsDag Date

	var easter Date

	var holidays []Holiday

	koningsDag = ruleDate(year, 4, 27)
	if (koningsDag).isSunday() {
		koningsDag = (koningsDag).subDay()
	}
	easter = c.easter(year)
	holidays = []Holiday{makeHoliday("Koningsdag", koningsDag, National, ""),
		makeHoliday("Eerste paasdag", easter, National, ""),
		makeHoliday("Tweede paasdag", (easter).addDay(), National, ""),
		makeHoliday("Hemelvaartsdag", (easter).addDays(39), National, ""),
		makeHoliday("Eerste pinksterdag", (easter).addDays(49), National, ""),
		makeHoliday("Tweede pinksterdag", (easter).addDays(50), National, "")}
	if (year % 5) == 0 {
		holidays = append(holidays, makeHoliday("Bevrijdingsdag", parseRuleDate(fmt.Sprint(year, "-05-05")), National, ""))
	}
	return holidays
}
