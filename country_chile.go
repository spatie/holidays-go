package holidays

import (
	"fmt"
)

type chileRules struct{ ruleContext }

func (c chileRules) allHolidays(year int) []Holiday {

	return []Holiday{makeHoliday("Año Nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Viernes Santo", parseRuleDate(fmt.Sprint(year, "-03-29")), National, ""),
		makeHoliday("Sábado Santo", parseRuleDate(fmt.Sprint(year, "-03-30")), National, ""),
		makeHoliday("Día del Trabajador", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Día de las Glorias Navales", parseRuleDate(fmt.Sprint(year, "-05-21")), National, ""),
		makeHoliday("Día Nacional de los Pueblos Indígenas", parseRuleDate(fmt.Sprint(year, "-06-20")), National, ""),
		makeHoliday("San Pedro y San Pablo", parseRuleDate(fmt.Sprint(year, "-06-29")), National, ""),
		makeHoliday("Día de la Virgen del Carmen", parseRuleDate(fmt.Sprint(year, "-07-16")), National, ""),
		makeHoliday("Asunción de la Virgen", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Independencia Nacional", parseRuleDate(fmt.Sprint(year, "-09-18")), National, ""),
		makeHoliday("Día de las Glorias del Ejército", parseRuleDate(fmt.Sprint(year, "-09-19")), National, ""),
		makeHoliday("Feriado añadido de Fiestas Patrias", parseRuleDate(fmt.Sprint(year, "-09-20")), National, ""),
		makeHoliday("Encuentro de Dos Mundos", parseRuleDate(fmt.Sprint(year, "-10-12")), National, ""),
		makeHoliday("Día de las Iglesias Evangélicas", parseRuleDate(fmt.Sprint(year, "-10-31")), National, ""),
		makeHoliday("Día de Todos los Santos", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Inmaculada Concepción", parseRuleDate(fmt.Sprint(year, "-12-08")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}
}
func (c chileRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Día de la Reforma", (easter).subDays(2), National, "")}
}
