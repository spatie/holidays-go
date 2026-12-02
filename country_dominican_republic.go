package holidays

import (
	"fmt"
)

type dominicanRepublicRules struct{ ruleContext }

func (c dominicanRepublicRules) allHolidays(year int) []Holiday {

	return []Holiday{makeHoliday("Año Nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Día de la Altagracia", parseRuleDate(fmt.Sprint(year, "-01-21")), National, ""),
		makeHoliday("Día de Duarte", parseRuleDate(fmt.Sprint(year, "-01-26")), National, ""),
		makeHoliday("Día de la Independencia", parseRuleDate(fmt.Sprint(year, "-02-27")), National, ""),
		makeHoliday("Día del Trabajo", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Día de la Restauración", parseRuleDate(fmt.Sprint(year, "-08-16")), National, ""),
		makeHoliday("Día de las Mercedes", parseRuleDate(fmt.Sprint(year, "-09-24")), National, ""),
		makeHoliday("Día de la Constitución", parseRuleDate(fmt.Sprint(year, "-11-06")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}
}
