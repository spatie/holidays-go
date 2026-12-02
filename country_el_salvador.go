package holidays

import (
	"fmt"
)

type elSalvadorRules struct{ ruleContext }

func (c elSalvadorRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Año Nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Día del Trabajo", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Día de la Madre", parseRuleDate(fmt.Sprint(year, "-05-10")), National, ""),
		makeHoliday("Día del Padre", parseRuleDate(fmt.Sprint(year, "-06-17")), National, ""),
		makeHoliday("Fiesta Divino Salvador del Mundo", parseRuleDate(fmt.Sprint(year, "-08-06")), National, ""),
		makeHoliday("Día de la Independencia", parseRuleDate(fmt.Sprint(year, "-09-15")), National, ""),
		makeHoliday("Día de Los Difuntos", parseRuleDate(fmt.Sprint(year, "-11-02")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c elSalvadorRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Jueves Santo", (easter).subDays(3), National, ""),
		makeHoliday("Viernes Santo", (easter).subDays(2), National, ""),
		makeHoliday("Sábado de Gloria", (easter).subDay(), National, "")}
}
