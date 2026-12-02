package holidays

import (
	"fmt"
)

type panamaRules struct{ ruleContext }

func (c panamaRules) allHolidays(year int) []Holiday {
	var fixedHolidays []Holiday

	fixedHolidays = []Holiday{makeHoliday("Año Nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Día de los Mártires", parseRuleDate(fmt.Sprint(year, "-01-09")), National, ""),
		makeHoliday("Día del Trabajador", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Separación de Panamá de Colombia", parseRuleDate(fmt.Sprint(year, "-11-03")), National, ""),
		makeHoliday("Día de los Símbolos Patrios", parseRuleDate(fmt.Sprint(year, "-11-04")), National, ""),
		makeHoliday("Día de Consolidación de la Separación de Panamá con Colombia en Colón", parseRuleDate(fmt.Sprint(year, "-11-05")), National, ""),
		makeHoliday("Grito de la Independencia", parseRuleDate(fmt.Sprint(year, "-11-10")), National, ""),
		makeHoliday("Independencia de Panamá de España", parseRuleDate(fmt.Sprint(year, "-11-28")), National, ""),
		makeHoliday("Día de las Madres", parseRuleDate(fmt.Sprint(year, "-12-08")), National, ""),
		makeHoliday("Día de los Caídos por la invasión de Estados Unidos a Panamá", parseRuleDate(fmt.Sprint(year, "-12-20")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}
	return concat(fixedHolidays, c.variableHolidays(year), c.calculateBridgeDays(fixedHolidays))
}
func (c panamaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Carnaval (Día 1)", (easter).subDays(50), National, ""),
		makeHoliday("Carnaval (Día 2)", (easter).subDays(49), National, ""),
		makeHoliday("Carnaval (Día 3)", (easter).subDays(48), National, ""),
		makeHoliday("Carnaval (Día 4)", (easter).subDays(47), National, ""),
		makeHoliday("Jueves Santo", (easter).subDays(3), National, ""),
		makeHoliday("Viernes Santo", (easter).subDays(2), National, ""),
		makeHoliday("Sábado de Gloria", (easter).subDays(1), National, "")}
}
func (c panamaRules) calculateBridgeDays(fixedHolidays []Holiday) []Holiday {
	var bridgeDays []Holiday

	var date Date

	bridgeDays = []Holiday{}
	for _, holiday := range fixedHolidays {
		date = holiday.Date
		if (date).isSunday() {
			bridgeDays = append(bridgeDays, makeHoliday(fmt.Sprint(holiday.Name, " (Puente)"), (date).addDay(), National, ""))
		}
	}
	return bridgeDays
}
