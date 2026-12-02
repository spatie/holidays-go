package holidays

import (
	"fmt"
)

type estoniaRules struct{ ruleContext }

func (c estoniaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Uusaasta", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Iseseisvuspäev", parseRuleDate(fmt.Sprint(year, "-02-24")), National, ""),
		makeHoliday("Kevadpüha", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Võidupüha", parseRuleDate(fmt.Sprint(year, "-06-23")), National, ""),
		makeHoliday("Jaanipäev", parseRuleDate(fmt.Sprint(year, "-06-24")), National, ""),
		makeHoliday("Taasiseseisvumispäev", parseRuleDate(fmt.Sprint(year, "-08-20")), National, ""),
		makeHoliday("Jõululaupäev", parseRuleDate(fmt.Sprint(year, "-12-24")), National, ""),
		makeHoliday("Esimene jõulupüha", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Teine jõulupüha", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c estoniaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Suur reede", (easter).subDays(2), National, ""),
		makeHoliday("Ülestõusmispühade 1. püha", easter, National, ""),
		makeHoliday("Nelipühade 1. püha", (easter).addDays(49), National, "")}
}
