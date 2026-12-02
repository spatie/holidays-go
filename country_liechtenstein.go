package holidays

import (
	"fmt"
)

type liechtensteinRules struct{ ruleContext }

func (c liechtensteinRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Neujahr", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Heilige Drei Könige", parseRuleDate(fmt.Sprint(year, "-01-06")), National, ""),
		makeHoliday("Tag der Arbeit", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Staatsfeiertag / Mariä Himmelfahrt", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Mariä Geburt", parseRuleDate(fmt.Sprint(year, "-09-08")), National, ""),
		makeHoliday("Allerheiligen", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Mariä Empfängnis", parseRuleDate(fmt.Sprint(year, "-12-08")), National, ""),
		makeHoliday("Weihnachten", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Stephanstag", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c liechtensteinRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Ostermontag", (easter).addDay(), National, ""),
		makeHoliday("Auffahrt", (easter).addDays(39), National, ""),
		makeHoliday("Pfingstmontag", (easter).addDays(50), National, ""),
		makeHoliday("Fronleichnam", (easter).addDays(60), National, "")}
}
