package holidays

import (
	"fmt"
)

type haitiRules struct{ ruleContext }

func (c haitiRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Nouvel an / Jour de l'Indépendance", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Jour des Aieux", parseRuleDate(fmt.Sprint(year, "-01-02")), National, ""),
		makeHoliday("Fête du Travail / Fête des Travailleurs", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Jour du Drapeau et de l'Université", parseRuleDate(fmt.Sprint(year, "-05-18")), National, ""),
		makeHoliday("L'Assomption de Marie", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Anniversaire de la mort de Dessalines", parseRuleDate(fmt.Sprint(year, "-10-17")), National, ""),
		makeHoliday("Toussaint", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Jour des Morts", parseRuleDate(fmt.Sprint(year, "-11-02")), National, ""),
		makeHoliday("Vertières", parseRuleDate(fmt.Sprint(year, "-11-18")), National, ""),
		makeHoliday("Noël", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c haitiRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Carnaval/Mardi Gras", (easter).subDays(47), National, ""),
		makeHoliday("Vendredi saint", (easter).subDays(2), National, "")}
}
