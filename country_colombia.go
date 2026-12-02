package holidays

import (
	"fmt"
)

type colombiaRules struct{ ruleContext }

func (c colombiaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Año Nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Día del Trabajo", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Día de la independencia", parseRuleDate(fmt.Sprint(year, "-07-20")), National, ""),
		makeHoliday("Batalla de Boyacá", parseRuleDate(fmt.Sprint(year, "-08-07")), National, ""),
		makeHoliday("Inmaculada Concepción", parseRuleDate(fmt.Sprint(year, "-12-08")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c colombiaRules) variableHolidays(year int) []Holiday {
	var easter Date

	var holidays []Holiday

	easter = c.easter(year)
	holidays = []Holiday{makeHoliday("Jueves Santo", (easter).subDays(3), National, ""),
		makeHoliday("Viernes Santo", (easter).subDays(2), National, ""),
		makeHoliday("Ascención de Jesús", (easter).addDays(43), National, ""),
		makeHoliday("Corpus Christi", (easter).addDays(64), National, ""),
		makeHoliday("Sagrado corazón de Jesús", (easter).addDays(71), National, ""),
		makeHoliday("Reyes Magos", c.emilianiHoliday(year, 1, 6), National, ""),
		makeHoliday("Día de San José", c.emilianiHoliday(year, 3, 19), National, ""),
		makeHoliday("San Pedro y San Pablo", c.emilianiHoliday(year, 6, 29), National, ""),
		makeHoliday("Asunción de la Virgen", c.emilianiHoliday(year, 8, 15), National, ""),
		makeHoliday("Día de la raza", c.emilianiHoliday(year, 10, 12), National, ""),
		makeHoliday("Todos los santos", c.emilianiHoliday(year, 11, 1), National, ""),
		makeHoliday("Independencia de Cartagena", c.emilianiHoliday(year, 11, 11), National, "")}
	if year >= 2026 {
		holidays = append(holidays, makeHoliday("Día de Nuestra Señora del Rosario de Chiquinquirá", c.emilianiHoliday(year, 7, 9), National, ""))
	}
	return holidays
}
func (c colombiaRules) emilianiHoliday(year int, month int, day int) Date {
	var dateObj Date

	dateObj = ruleDate(year, month, day)
	if (dateObj).is("Monday") {
		return dateObj
	}
	return (dateObj).next("Monday")
}
