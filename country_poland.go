package holidays

import (
	"fmt"
)

type polandRules struct{ ruleContext }

func (c polandRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Nowy Rok", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Święto Trzech Króli", parseRuleDate(fmt.Sprint(year, "-01-06")), National, ""),
		makeHoliday("Święto Pracy", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Święto Konstytucji 3 Maja", parseRuleDate(fmt.Sprint(year, "-05-03")), National, ""),
		makeHoliday("Święto Wojska Polskiego, Wniebowzięcie Najświętszej Maryi Panny", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Wszystkich Świętych", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Święto Niepodległości", parseRuleDate(fmt.Sprint(year, "-11-11")), National, ""),
		makeHoliday("Boże Narodzenie", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Drugi Dzień Bożego Narodzenia", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c polandRules) variableHolidays(year int) []Holiday {
	var easter Date

	var variableHolidays []Holiday

	easter = c.easter(year)
	variableHolidays = []Holiday{makeHoliday("Wielkanoc", easter, National, ""),
		makeHoliday("Poniedziałek Wielkanocny", (easter).addDay(), National, ""),
		makeHoliday("Zielone Świątki", (easter).addWeeks(7), National, ""),
		makeHoliday("Boże Ciało", (easter).addDays(60), National, "")}
	if year >= 2025 {
		variableHolidays = append(variableHolidays, makeHoliday("wigilii Bożego Narodzenia", parseRuleDate(fmt.Sprint(year, "-12-24")), National, ""))
	}
	return variableHolidays
}
