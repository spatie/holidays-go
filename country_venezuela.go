package holidays

import (
	"fmt"
)

type venezuelaRules struct{ ruleContext }

func (c venezuelaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Año nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Declaración de la Independencia", parseRuleDate(fmt.Sprint(year, "-04-19")), National, ""),
		makeHoliday("Día del Trabajador", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Aniversario de la Batalla de Carabobo", parseRuleDate(fmt.Sprint(year, "-06-24")), National, ""),
		makeHoliday("Día de la Independencia", parseRuleDate(fmt.Sprint(year, "-07-05")), National, ""),
		makeHoliday("Natalicio de Simón Bolívar", parseRuleDate(fmt.Sprint(year, "-07-24")), National, ""),
		makeHoliday("Día de la Resistencia Indígena", parseRuleDate(fmt.Sprint(year, "-10-12")), National, ""),
		makeHoliday("Víspera de Navidad", parseRuleDate(fmt.Sprint(year, "-12-24")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Día de Fin de Año", parseRuleDate(fmt.Sprint(year, "-12-31")), National, "")}, c.variableHolidays(year))
}
func (c venezuelaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Lunes de Carnaval", (easter).subDays(48), National, ""),
		makeHoliday("Martes de Carnaval", (easter).subDays(47), National, ""),
		makeHoliday("Jueves Santo", (easter).subDays(3), National, ""),
		makeHoliday("Viernes Santo", (easter).subDays(2), National, "")}
}
