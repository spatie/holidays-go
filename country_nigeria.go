package holidays

import (
	"fmt"
)

type nigeriaRules struct{ ruleContext }

func (c nigeriaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("New Year's Day", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Worker's Day", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Democracy Day", parseRuleDate(fmt.Sprint(year, "-06-12")), National, ""),
		makeHoliday("Independence Day", parseRuleDate(fmt.Sprint(year, "-10-01")), National, ""),
		makeHoliday("Christmas Day", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Boxing Day", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c nigeriaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Good Friday", (easter).subDays(2), National, ""),
		makeHoliday("Easter Monday", (easter).addDay(), National, "")}
}
