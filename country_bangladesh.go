package holidays

import (
	"fmt"
)

type bangladeshRules struct{ ruleContext }

func (c bangladeshRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("International Mother Language Day", parseRuleDate(fmt.Sprint(year, "-02-21")), National, ""),
		makeHoliday("Birthday of Sheikh Mujibur Rahman", parseRuleDate(fmt.Sprint(year, "-03-17")), National, ""),
		makeHoliday("Independence Day", parseRuleDate(fmt.Sprint(year, "-03-26")), National, ""),
		makeHoliday("Bengali New Year", parseRuleDate(fmt.Sprint(year, "-04-14")), National, ""),
		makeHoliday("May Day", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("National Mourning Day", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Victory Day", parseRuleDate(fmt.Sprint(year, "-12-16")), National, ""),
		makeHoliday("Christmas Day", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c bangladeshRules) variableHolidays(year int) []Holiday {

	return []Holiday{}
}
