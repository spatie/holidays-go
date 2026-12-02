package holidays

import (
	"fmt"
)

type hungaryRules struct{ ruleContext }

func (c hungaryRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Újév", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("1848-as forradalom évfordulója", parseRuleDate(fmt.Sprint(year, "-03-15")), National, ""),
		makeHoliday("A munka ünnepe", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Államalapítás ünnepe", parseRuleDate(fmt.Sprint(year, "-08-20")), National, ""),
		makeHoliday("1956-os forradalom évfordulója", parseRuleDate(fmt.Sprint(year, "-10-23")), National, ""),
		makeHoliday("Mindenszentek", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Karácsony", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Karácsony másnapja", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c hungaryRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Nagypéntek", (easter).subDays(2), National, ""),
		makeHoliday("Húsvéthétfő", (easter).addDay(), National, ""),
		makeHoliday("Pünkösdhétfő", (easter).addDays(50), National, "")}
}
