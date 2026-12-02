package holidays

import (
	"fmt"
)

type guatemalaRules struct{ ruleContext }

func (c guatemalaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Año Nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Día de los Trabajadores", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Día del Ejército", parseRuleDate(fmt.Sprint(year, "-06-30")), National, ""),
		makeHoliday("Día de la Independencia", parseRuleDate(fmt.Sprint(year, "-09-15")), National, ""),
		makeHoliday("Día de la Revolución", parseRuleDate(fmt.Sprint(year, "-10-20")), National, ""),
		makeHoliday("Día de Todos los Santos", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c guatemalaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Jueves Santo", (easter).subDays(3), National, ""),
		makeHoliday("Viernes Santo", (easter).subDays(2), National, ""),
		makeHoliday("Sábado Santo", (easter).subDays(1), National, "")}
}
