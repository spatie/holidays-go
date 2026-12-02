package holidays

import (
	"fmt"
)

type moldovaRules struct{ ruleContext }

func (c moldovaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Anul Nou", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Crăciunul pe stil vechi", parseRuleDate(fmt.Sprint(year, "-01-07")), National, ""),
		makeHoliday("A doua zi de Crăciun pe stil vechi", parseRuleDate(fmt.Sprint(year, "-01-08")), National, ""),
		makeHoliday("Ziua Internațională a Femeii", parseRuleDate(fmt.Sprint(year, "-03-08")), National, ""),
		makeHoliday("Ziua Muncii", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Ziua Europei", parseRuleDate(fmt.Sprint(year, "-05-09")), National, ""),
		makeHoliday("Ziua Internațională a Copilului", parseRuleDate(fmt.Sprint(year, "-06-01")), National, ""),
		makeHoliday("Ziua Independenței", parseRuleDate(fmt.Sprint(year, "-08-27")), National, ""),
		makeHoliday("Ziua Limbii Române", parseRuleDate(fmt.Sprint(year, "-08-31")), National, ""),
		makeHoliday("Crăciunul pe stil nou", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c moldovaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.orthodoxEaster(year)
	return []Holiday{makeHoliday("Prima zi de Paște", easter, National, ""),
		makeHoliday("A doua zi de Paște", (easter).addDay(), National, ""),
		makeHoliday("Paștele Blajinilor", (easter).addDays(8), National, "")}
}
