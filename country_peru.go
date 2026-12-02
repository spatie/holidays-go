package holidays

import (
	"fmt"
)

type peruRules struct{ ruleContext }

func (c peruRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Año nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Día del Trabajo", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Batalla de Arica y Día de la bandera", parseRuleDate(fmt.Sprint(year, "-06-07")), National, ""),
		makeHoliday("Día de San Pedro y San Pablo", parseRuleDate(fmt.Sprint(year, "-06-29")), National, ""),
		makeHoliday("Día de la Fuerza Aérea del Perú", parseRuleDate(fmt.Sprint(year, "-07-23")), National, ""),
		makeHoliday("Día de la Independencia", parseRuleDate(fmt.Sprint(year, "-07-28")), National, ""),
		makeHoliday("Fiestas Patrias", parseRuleDate(fmt.Sprint(year, "-07-29")), National, ""),
		makeHoliday("Batalla de Junín", parseRuleDate(fmt.Sprint(year, "-08-06")), National, ""),
		makeHoliday("Santa Rosa de Lima", parseRuleDate(fmt.Sprint(year, "-08-30")), National, ""),
		makeHoliday("Combate de Angamos", parseRuleDate(fmt.Sprint(year, "-10-08")), National, ""),
		makeHoliday("Día de Todos los Santos", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Inmaculada Concepción", parseRuleDate(fmt.Sprint(year, "-12-08")), National, ""),
		makeHoliday("Batalla de Ayacucho", parseRuleDate(fmt.Sprint(year, "-12-09")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c peruRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Jueves Santo", (easter).subDays(3), National, ""),
		makeHoliday("Viernes Santo", (easter).subDays(2), National, "")}
}
