package holidays

import (
	"fmt"
)

type romaniaRules struct{ ruleContext }

func (c romaniaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Anul Nou", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("A doua zi de Anul Nou", parseRuleDate(fmt.Sprint(year, "-01-02")), National, ""),
		makeHoliday("Bobotează", parseRuleDate(fmt.Sprint(year, "-01-06")), National, ""),
		makeHoliday("Sfântul Ion", parseRuleDate(fmt.Sprint(year, "-01-07")), National, ""),
		makeHoliday("Ziua Unirii Principatelor Române", parseRuleDate(fmt.Sprint(year, "-01-24")), National, ""),
		makeHoliday("Ziua Muncii", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Ziua Copilului", parseRuleDate(fmt.Sprint(year, "-06-01")), National, ""),
		makeHoliday("Adormirea Maicii Domnului", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Sfântul Andrei", parseRuleDate(fmt.Sprint(year, "-11-30")), National, ""),
		makeHoliday("Ziua Națională", parseRuleDate(fmt.Sprint(year, "-12-01")), National, ""),
		makeHoliday("Crăciunul", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("A doua zi de Crăciun", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c romaniaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.orthodoxEaster(year)
	return []Holiday{makeHoliday("Vinerea Mare", (easter).subDays(2), National, ""),
		makeHoliday("Paștele", easter, National, ""),
		makeHoliday("A doua zi de Paște", (easter).addDay(), National, ""),
		makeHoliday("Rusaliile", (easter).addDays(49), National, ""),
		makeHoliday("A doua zi de Rusalii", (easter).addDays(50), National, "")}
}
