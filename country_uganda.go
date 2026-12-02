package holidays

import (
	"fmt"
)

type ugandaRules struct{ ruleContext }

func (c ugandaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("New Year's  Day", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("NRM Liberation Day", parseRuleDate(fmt.Sprint(year, "-01-26")), National, ""),
		makeHoliday("Archbishop Janani Luwum Day", parseRuleDate(fmt.Sprint(year, "-02-16")), National, ""),
		makeHoliday("International Women's Day", parseRuleDate(fmt.Sprint(year, "-03-08")), National, ""),
		makeHoliday("Labour Day", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Martyrs' Day", parseRuleDate(fmt.Sprint(year, "-06-03")), National, ""),
		makeHoliday("National Hereos Day", parseRuleDate(fmt.Sprint(year, "-06-09")), National, ""),
		makeHoliday("Independence Day", parseRuleDate(fmt.Sprint(year, "-10-09")), National, ""),
		makeHoliday("Christmas Day", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Boxing Day", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c ugandaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Good Friday", (easter).subDays(2), National, ""),
		makeHoliday("Easter Monday", (easter).addDay(), National, "")}
}
