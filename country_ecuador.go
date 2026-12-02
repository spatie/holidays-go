package holidays

import (
	"fmt"
)

type ecuadorRules struct{ ruleContext }

func (c ecuadorRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("New Year's Day", parseRuleDate(fmt.Sprint(year, "-01-01")), National, "")}, c.variableHolidays(year))
}
func (c ecuadorRules) nearestDay(year int, month int, day int) Date {
	var date Date

	date = ruleDate(year, month, day)
	if (date).is("Tuesday") || (date).is("Saturday") {
		return (date).subDay()
	}
	if (date).is("Sunday") {
		return (date).addDay()
	}
	if (date).is("Wednesday") || (date).is("Thursday") {
		return (date).next(5)
	}
	return date
}
func (c ecuadorRules) getChristmasHoliday(year int) Date {
	var observedChristmasDay Date

	if year == 2022 {
		observedChristmasDay = c.sundayToNextMonday(ruleDate(year, 12, 25))
		if !(observedChristmasDay).IsZero() {
			return observedChristmasDay
		}
	}
	return ruleDate(year, 12, 25)
}
func (c ecuadorRules) variableHolidays(year int) []Holiday {
	var easter Date

	var ashWednesday Date

	easter = c.easter(year)
	ashWednesday = (easter).subDays(46)
	return []Holiday{makeHoliday("Holy Friday", (easter).subDays(2), National, ""),
		makeHoliday("Carnival Monday", (ashWednesday).subDays(2), National, ""),
		makeHoliday("Carnival Tuesday", (ashWednesday).subDay(), National, ""),
		makeHoliday("Labor Day", c.nearestDay(year, 5, 1), National, ""),
		makeHoliday("Battle of Pichincha", c.nearestDay(year, 5, 24), National, ""),
		makeHoliday("Independence Day", c.nearestDay(year, 8, 10), National, ""),
		makeHoliday("Independence Of Guayaquil", c.nearestDay(year, 10, 9), National, ""),
		makeHoliday("All Souls' Day", c.nearestDay(year, 11, 2), National, ""),
		makeHoliday("Independence Of Cuenca", c.nearestDay(year, 11, 3), National, ""),
		makeHoliday("Christmas", c.getChristmasHoliday(year), National, "")}
}
