package holidays

import (
	"fmt"
)

type denmarkRules struct{ ruleContext }

func (c denmarkRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Nytår", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Juleaften", parseRuleDate(fmt.Sprint(year, "-12-24")), National, ""),
		makeHoliday("Juledag", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Anden Juledag", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c denmarkRules) variableHolidays(year int) []Holiday {
	var easter Date

	var holidays []Holiday

	easter = c.easter(year)
	holidays = []Holiday{makeHoliday("Skærtorsdag", (easter).subDays(3), National, ""),
		makeHoliday("Langfredag", (easter).subDays(2), National, ""),
		makeHoliday("Påskedag", easter, National, ""),
		makeHoliday("Anden Påskedag", (easter).addDay(), National, ""),
		makeHoliday("Kristi Himmelfartsdag", (easter).addDays(39), National, ""),
		makeHoliday("Pinse", (easter).addDays(49), National, ""),
		makeHoliday("Anden Pinsedag", (easter).addDays(50), National, "")}
	if year < 2024 {
		holidays = append(holidays, makeHoliday("Store Bededag", (easter).addDays(26), National, ""))
	}
	return holidays
}
