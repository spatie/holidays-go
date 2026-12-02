package holidays

import (
	"fmt"
)

type nicaraguaRules struct{ ruleContext }

func (c nicaraguaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Año nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Día internacional de los trabajadores", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Día de las madres", parseRuleDate(fmt.Sprint(year, "-05-30")), National, ""),
		makeHoliday("Aniversario de la revolución", parseRuleDate(fmt.Sprint(year, "-07-19")), National, ""),
		makeHoliday("Aniversario de la batalla de san jacinto", parseRuleDate(fmt.Sprint(year, "-09-14")), National, ""),
		makeHoliday("Aniversario de la independencia", parseRuleDate(fmt.Sprint(year, "-09-15")), National, ""),
		makeHoliday("Día de la inmaculada concepción", parseRuleDate(fmt.Sprint(year, "-12-08")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.holidaysIntroducedIn2026(year), c.variableHolidays(year))
}
func (c nicaraguaRules) holidaysIntroducedIn2026(year int) []Holiday {

	if year < 2026 {
		return []Holiday{}
	}
	return []Holiday{makeHoliday("Día de Rubén Darío", parseRuleDate(fmt.Sprint(year, "-01-18")), National, ""),
		makeHoliday("Día nacional de la reconciliación y la paz", parseRuleDate(fmt.Sprint(year, "-02-02")), National, ""),
		makeHoliday("Día de Augusto C. Sandino", parseRuleDate(fmt.Sprint(year, "-02-21")), National, ""),
		makeHoliday("Día de Carlos Fonseca Amador", parseRuleDate(fmt.Sprint(year, "-11-08")), National, "")}
}
func (c nicaraguaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Jueves santo", (easter).subDays(3), National, ""),
		makeHoliday("Viernes santo", (easter).subDays(2), National, "")}
}
