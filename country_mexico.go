package holidays

import (
	"fmt"
)

type mexicoRules struct{ ruleContext }

func (c mexicoRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Año Nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Día Internacional de los Trabajadores", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Día de Independencia", parseRuleDate(fmt.Sprint(year, "-09-16")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c mexicoRules) variableHolidays(year int) []Holiday {
	var constitutionDay Date

	var benitoJuarezBirth Date

	var revolutionDay Date

	var holidays []Holiday

	var executiveChange Date

	constitutionDay = parseRuleDate(fmt.Sprint("first monday of february ", year)).subDay()
	benitoJuarezBirth = parseRuleDate(fmt.Sprint("third monday of March ", year)).subDay()
	revolutionDay = parseRuleDate(fmt.Sprint("third monday of november ", year)).subDay()
	holidays = []Holiday{makeHoliday("Día de la Constitución", constitutionDay, National, ""),
		makeHoliday("Natalicio de Benito Juárez", benitoJuarezBirth, National, ""),
		makeHoliday("Día de la Revolución", revolutionDay, National, "")}
	executiveChange = c.governmentChangeDate(year)
	if !(executiveChange).IsZero() {
		holidays = append(holidays, makeHoliday("Cambio de Gobierno", executiveChange, National, ""))
	}
	return holidays
}
func (c mexicoRules) governmentChangeDate(year int) Date {
	var baseYear int

	baseYear = 1946
	if ((year - baseYear) % 6) == 0 {
		return ruleDate(year, 10, 1).subDay()
	}
	return Date{}
}
