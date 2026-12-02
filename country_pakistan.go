package holidays

import (
	"fmt"
)

type pakistanRules struct{ ruleContext }

func (c pakistanRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Kashmir Solidarity Day", parseRuleDate(fmt.Sprint(year, "-02-05")), National, ""),
		makeHoliday("Pakistan Day", parseRuleDate(fmt.Sprint(year, "-03-23")), National, ""),
		makeHoliday("Labour Day", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Independence Day", parseRuleDate(fmt.Sprint(year, "-08-14")), National, ""),
		makeHoliday("Iqbal Day", parseRuleDate(fmt.Sprint(year, "-11-09")), National, ""),
		makeHoliday("Quaid-e-Azam Day", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c pakistanRules) variableHolidays(year int) []Holiday {

	return []Holiday{}
}
