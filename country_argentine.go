package holidays

import (
	"fmt"
)

type argentineRules struct{ ruleContext }

func (c argentineRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Día de Año Nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Carnaval", parseRuleDate(fmt.Sprint(year, "-02-12")), National, ""),
		makeHoliday("Carnaval Día 2", parseRuleDate(fmt.Sprint(year, "-02-13")), National, ""),
		makeHoliday("Día Nacional de la Memoria por la Verdad y la Justicia", parseRuleDate(fmt.Sprint(year, "-03-24")), National, ""),
		makeHoliday("Día del Veterano y de los Caídos en la Guerra de Malvinas", parseRuleDate(fmt.Sprint(year, "-04-02")), National, ""),
		makeHoliday("Día del Trabajador", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Revolución de Mayo", parseRuleDate(fmt.Sprint(year, "-05-25")), National, ""),
		makeHoliday("Paso a la Inmortalidad del General Manuel Belgrano", parseRuleDate(fmt.Sprint(year, "-06-20")), National, ""),
		makeHoliday("Día de la Independencia", parseRuleDate(fmt.Sprint(year, "-07-09")), National, ""),
		makeHoliday("Día de la Inmaculada Concepción de María", parseRuleDate(fmt.Sprint(year, "-12-08")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c argentineRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Viernes Santo", (easter).subDays(2), National, "")}
}
