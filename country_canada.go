package holidays

import (
	"fmt"
)

type canadaRules struct{ ruleContext }

func (c canadaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("New Year's Day", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Canada Day", parseRuleDate(fmt.Sprint(year, "-07-01")), National, ""),
		makeHoliday("Civic Holiday", parseRuleDate(fmt.Sprint("first monday of August ", year)), National, ""),
		makeHoliday("Labour Day", parseRuleDate(fmt.Sprint("first monday of September ", year)), National, ""),
		makeHoliday("National Day for Truth and Reconciliation", parseRuleDate(fmt.Sprint(year, "-09-30")), National, ""),
		makeHoliday("Remembrance Day", parseRuleDate(fmt.Sprint(year, "-11-11")), National, ""),
		makeHoliday("Christmas Day", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Boxing Day", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c canadaRules) variableHolidays(year int) []Holiday {
	var easter Date

	var victoriaDay Date

	easter = c.easter(year)
	victoriaDay = (ruleDate(year, 5, 25)).previous("Monday")
	return []Holiday{makeHoliday("Victoria Day", victoriaDay, National, ""),
		makeHoliday("Good Friday", (easter).subDays(2), National, ""),
		makeHoliday("Easter Monday", (easter).addDay(), National, ""),
		makeHoliday("Thanksgiving", parseRuleDate(fmt.Sprint("second monday of October ", year)), National, "")}
}
