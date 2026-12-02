package holidays

import (
	"fmt"
)

type norwayRules struct{ ruleContext }

func (c norwayRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Første nyttårsdag", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Arbeidernes dag", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Grunnlovsdag", parseRuleDate(fmt.Sprint(year, "-05-17")), National, ""),
		makeHoliday("Første juledag", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Andre juledag", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c norwayRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Skjærtorsdag", (easter).subDays(3), National, ""),
		makeHoliday("Langfredag", (easter).subDays(2), National, ""),
		makeHoliday("Første påskedag", easter, National, ""),
		makeHoliday("Andre påskedag,", (easter).addDay(), National, ""),
		makeHoliday("Kristi Himmelfartsdag", (easter).addDays(39), National, ""),
		makeHoliday("Første pinsedag", (easter).addDays(49), National, ""),
		makeHoliday("Andre pinsedag", (easter).addDays(50), National, "")}
}
