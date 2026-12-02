package holidays

import (
	"fmt"
)

type austriaRules struct{ ruleContext }

func (c austriaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Neujahr", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Heilige Drei Könige", parseRuleDate(fmt.Sprint(year, "-01-06")), National, ""),
		makeHoliday("Staatsfeiertag", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Mariä Himmelfahrt", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Nationalfeiertag", parseRuleDate(fmt.Sprint(year, "-10-26")), National, ""),
		makeHoliday("Allerheiligen", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Mariä Empfängnis", parseRuleDate(fmt.Sprint(year, "-12-08")), National, ""),
		makeHoliday("Christtag", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Stefanitag", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c austriaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Ostermontag", (easter).addDay(), National, ""),
		makeHoliday("Christi Himmelfahrt", (easter).addDays(39), National, ""),
		makeHoliday("Pfingstmontag", (easter).addDays(50), National, ""),
		makeHoliday("Fronleichnam", (easter).addDays(60), National, "")}
}
