package holidays

import (
	"fmt"
)

type malawiRules struct{ ruleContext }

func (c malawiRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("New Years  Day", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("John Chilembwe Day", parseRuleDate(fmt.Sprint(year, "-01-15")), National, ""),
		makeHoliday("Martyrs Day", parseRuleDate(fmt.Sprint(year, "-03-03")), National, ""),
		makeHoliday("Labour Day", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Kamuzu Day", parseRuleDate(fmt.Sprint(year, "-05-14")), National, ""),
		makeHoliday("Independence Day", parseRuleDate(fmt.Sprint(year, "-07-06")), National, ""),
		makeHoliday("Mothers Day", parseRuleDate(fmt.Sprint(year, "-10-15")), National, ""),
		makeHoliday("Christmas Day", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Boxing Day", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c malawiRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Good Friday", (easter).subDays(2), National, ""),
		makeHoliday("Easter Monday", (easter).addDay(), National, "")}
}
