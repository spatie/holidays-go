package holidays

import (
	"fmt"
)

type hondurasRules struct{ ruleContext }

func (c hondurasRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Año Nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Día del Trabajo", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Día de la Independencia", parseRuleDate(fmt.Sprint(year, "-09-15")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c hondurasRules) variableHolidays(year int) []Holiday {
	var easter Date

	var morazanicWeek map[string]Date

	var dayOfTheAmericas Date

	easter = c.easter(year)
	morazanicWeek = c.getMorazanicWeek(year)
	dayOfTheAmericas = c.getDayOfTheAmericas(year, easter)
	return concat([]Holiday{makeHoliday("Jueves Santo", (easter).subDays(3), National, ""),
		makeHoliday("Viernes Santo", (easter).subDays(2), National, ""),
		makeHoliday("Sábado Santo", (easter).subDays(1), National, ""),
		makeHoliday("Día de las Américas", dayOfTheAmericas, National, ""),
		makeHoliday("Feriado Morazánico (3 Octubre)", morazanicWeek["miercoles"], National, ""),
		makeHoliday("Feriado Morazánico (12 Octubre)", morazanicWeek["jueves"], National, ""),
		makeHoliday("Feriado Morazánico (21 Octubre)", morazanicWeek["viernes"], National, "")})
}
func (c hondurasRules) getDayOfTheAmericas(year int, easter Date) Date {
	var date Date

	var juevesSanto Date

	var sabadoSanto Date

	var lunesPosteriorSS Date

	date = ruleDate(year, 4, 14)
	juevesSanto = (easter).subDays(3)
	sabadoSanto = (easter).subDays(1)
	lunesPosteriorSS = (sabadoSanto).addDays(2)
	if (date).isBetween(((date).startOfWeek()).addDay(), ((date).endOfWeek()).subDays(2)) {
		if (date).isBetween((juevesSanto).subDays(2), sabadoSanto) {
			return lunesPosteriorSS
		}
		return (date).next(1)
	}
	if (date).isWeekend() {
		return date
	}
	return date
}
func (c hondurasRules) getMorazanicWeek(year int) map[string]Date {
	var startOfMonth Date

	var miercoles Date

	startOfMonth = ruleDate(year, 10, 1)
	miercoles = (startOfMonth).firstOfMonth(3)
	return map[string]Date{"miercoles": miercoles,
		"jueves":  (miercoles).addDay(),
		"viernes": (miercoles).addDays(2)}
}
