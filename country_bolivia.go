package holidays

import (
	"fmt"
)

type boliviaRules struct{ ruleContext }

func (c boliviaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Día de Año Nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Día del Estado Plurinacional", parseRuleDate(fmt.Sprint(year, "-01-22")), National, ""),
		makeHoliday("Día del Trabajador", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Año Nuevo Aymara", parseRuleDate(fmt.Sprint(year, "-06-21")), National, ""),
		makeHoliday("Día de la Independencia", parseRuleDate(fmt.Sprint(year, "-08-06")), National, ""),
		makeHoliday("Día de Todos los Santos", parseRuleDate(fmt.Sprint(year, "-11-02")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c boliviaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Lunes de Carnaval", ((easter).subWeeks(6)).subDays(6), National, ""),
		makeHoliday("Martes de Carnaval", ((easter).subWeeks(6)).subDays(5), National, ""),
		makeHoliday("Viernes Santo", (easter).subDays(2), National, ""),
		makeHoliday("Corpus Christi", ((easter).addWeeks(8)).addDays(4), National, "")}
}
