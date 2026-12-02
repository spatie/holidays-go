package holidays

import (
	"fmt"
)

type philippinesRules struct{ ruleContext }

func (c philippinesRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("New Year's Day", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Araw ng Kagitingan", parseRuleDate(fmt.Sprint(year, "-04-09")), National, ""),
		makeHoliday("Labor Day", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Independence Day", parseRuleDate(fmt.Sprint(year, "-06-12")), National, ""),
		makeHoliday("Bonifacio Day", parseRuleDate(fmt.Sprint(year, "-11-27")), National, ""),
		makeHoliday("Christmas Day", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Rizal Day", parseRuleDate(fmt.Sprint(year, "-12-30")), National, "")}, c.variableHolidays(year))
}
func (c philippinesRules) variableHolidays(year int) []Holiday {
	var nationalHeroes Date

	var easter Date

	nationalHeroes = parseRuleDate(fmt.Sprint("last monday of august ", year))
	easter = c.easter(year)
	return []Holiday{makeHoliday("Maundy Thursday", (easter).subDays(3), National, ""),
		makeHoliday("Good Friday", (easter).subDays(2), National, ""),
		makeHoliday("National Heroes Day", nationalHeroes, National, "")}
}
