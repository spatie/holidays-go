package holidays

import (
	"fmt"
)

type luxembourgRules struct{ ruleContext }

func (c luxembourgRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Neijoerschdag", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Dag vun der Aarbecht", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Europadag", parseRuleDate(fmt.Sprint(year, "-05-09")), National, ""),
		makeHoliday("Nationalfeierdag", parseRuleDate(fmt.Sprint(year, "-06-23")), National, ""),
		makeHoliday("Mariä Himmelfahrt", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Allerhellgen", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Chrëschtdag", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Stiefesdag", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c luxembourgRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Ouschterméindeg", (easter).addDay(), National, ""),
		makeHoliday("Christi Himmelfahrt", (easter).addDays(39), National, ""),
		makeHoliday("Péngschtméindeg", (easter).addDays(50), National, "")}
}
