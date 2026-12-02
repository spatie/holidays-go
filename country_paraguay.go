package holidays

import (
	"fmt"
)

type paraguayRules struct{ ruleContext }

func (c paraguayRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Año Nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Día de los Héroes", parseRuleDate(fmt.Sprint(year, "-03-01")), National, ""),
		makeHoliday("Día del Trabajador", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Día de la Independencia Nacional", parseRuleDate(fmt.Sprint(year, "-05-15")), National, ""),
		makeHoliday("Fundación de Asunción", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Batalla de Boquerón", parseRuleDate(fmt.Sprint(year, "-09-29")), National, ""),
		makeHoliday("Virgen de Caacupé", parseRuleDate(fmt.Sprint(year, "-12-08")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c paraguayRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Paz del Chaco", c.chacoArmistice(year), National, ""),
		makeHoliday("Jueves Santo", (easter).subDays(3), National, ""),
		makeHoliday("Viernes Santo", (easter).subDays(2), National, "")}
}
func (c paraguayRules) chacoArmistice(year int) Date {

	return ruleDate(year, 06, func() int {
		if year == 2014 {
			return 16
		}
		return 12
	}())
}
