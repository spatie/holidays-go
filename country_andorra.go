package holidays

import (
	"fmt"
)

type andorraRules struct{ ruleContext }

func (c andorraRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Any nou", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Reis", parseRuleDate(fmt.Sprint(year, "-01-06")), National, ""),
		makeHoliday("Dia de la Constitució", parseRuleDate(fmt.Sprint(year, "-03-14")), National, ""),
		makeHoliday("Festa del Treball", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Assumpció", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Mare de Déu de Meritxell", parseRuleDate(fmt.Sprint(year, "-09-08")), National, ""),
		makeHoliday("Tots Sants", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Immaculada Concepció", parseRuleDate(fmt.Sprint(year, "-11-08")), National, ""),
		makeHoliday("Nadal", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Sant Esteve", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c andorraRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Divendres Sant", (easter).subDays(2), National, ""),
		makeHoliday("Dilluns de Pasqua", (easter).addDay(), National, ""),
		makeHoliday("Dilluns de Pentecosta", (easter).addDays(50), National, "")}
}
