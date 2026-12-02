package holidays

import (
	"fmt"
)

type zambiaRules struct{ ruleContext }

func (c zambiaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("New Year", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("International Womens Day", parseRuleDate(fmt.Sprint(year, "-03-08")), National, ""),
		makeHoliday("Youth Day", parseRuleDate(fmt.Sprint(year, "-03-12")), National, ""),
		makeHoliday("Birthday of Kenneth Kaunda", parseRuleDate(fmt.Sprint(year, "-04-28")), National, ""),
		makeHoliday("Labour Day", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Africa Day", parseRuleDate(fmt.Sprint(year, "-05-25")), National, ""),
		makeHoliday("Heroes Day", parseRuleDate(fmt.Sprint(year, "-07-01")), National, ""),
		makeHoliday("Unity Day", parseRuleDate(fmt.Sprint(year, "-07-02")), National, ""),
		makeHoliday("Farmers Day", parseRuleDate(fmt.Sprint(year, "-08-01")), National, ""),
		makeHoliday("National Prayer Day", parseRuleDate(fmt.Sprint(year, "-10-18")), National, ""),
		makeHoliday("Independence Day", parseRuleDate(fmt.Sprint(year, "-10-24")), National, ""),
		makeHoliday("Christmas Day", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c zambiaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Good Friday", (easter).subDays(2), National, ""),
		makeHoliday("Easter Monday", (easter).addDay(), National, "")}
}
