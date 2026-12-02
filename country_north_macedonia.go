package holidays

import (
	"fmt"
)

type northMacedoniaRules struct{ ruleContext }

func (c northMacedoniaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Нова година", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Божик, првиот ден на Божик според православниот календар", parseRuleDate(fmt.Sprint(year, "-01-07")), National, ""),
		makeHoliday("Ден на трудот", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Св. Кирил и Методиј - Ден на сесловенските просветители", parseRuleDate(fmt.Sprint(year, "-05-24")), National, ""),
		makeHoliday("Ден на Републиката", parseRuleDate(fmt.Sprint(year, "-08-02")), National, ""),
		makeHoliday("Ден на независноста", parseRuleDate(fmt.Sprint(year, "-09-08")), National, ""),
		makeHoliday("Ден на народното востание", parseRuleDate(fmt.Sprint(year, "-10-11")), National, ""),
		makeHoliday("Ден на македонската револуционерна борба", parseRuleDate(fmt.Sprint(year, "-10-23")), National, ""),
		makeHoliday("Св. Климент Охридски", parseRuleDate(fmt.Sprint(year, "-12-08")), National, "")}, c.variableHolidays(year))
}
func (c northMacedoniaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.orthodoxEaster(year)
	return []Holiday{makeHoliday("Велигден, вториот ден на Велигден според православниот календар", (easter).addDay(), National, "")}
}
