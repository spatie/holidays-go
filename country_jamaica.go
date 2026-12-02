package holidays

import (
	"fmt"
)

type jamaicaRules struct{ ruleContext }

func (c jamaicaRules) allHolidays(year int) []Holiday {

	return concat(c.fixedHolidays(year), c.variableHolidays(year))
}
func (c jamaicaRules) fixedHolidays(year int) []Holiday {
	var holidays map[string]Date

	var result []Holiday

	var observedDay Date

	holidays = map[string]Date{"New Year's Day": ruleDate(year, 1, 1),
		"Labour Day":       ruleDate(year, 5, 23),
		"Emancipation Day": ruleDate(year, 8, 1),
		"Independence Day": ruleDate(year, 8, 6),
		"Christmas Day":    ruleDate(year, 12, 25),
		"Boxing Day":       ruleDate(year, 12, 26)}
	result = []Holiday{}
	for name, date := range holidays {
		observedDay = func() Date {
			switch name {
			case "Labour Day", "Boxing Day":
				return c.observed(name, date, year)
			default:
				return c.sundayToNextMonday(date)
			}
		}()
		if !(observedDay).IsZero() {
			result = append(result, makeHoliday(fmt.Sprint(name, " Observed"), observedDay, National, ""))
		} else {
			result = append(result, makeHoliday(name, date, National, ""))
		}
	}
	return result
}
func (c jamaicaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Ash Wednesday", (easter).subDays(46), National, ""),
		makeHoliday("Good Friday", (easter).subDays(2), National, ""),
		makeHoliday("Easter Monday", (easter).addDay(), National, ""),
		makeHoliday("National Heroes Day", parseRuleDate(fmt.Sprint("third monday of October ", year)), National, "")}
}
func (c jamaicaRules) observed(name string, date Date, year int) Date {
	var holiday Date

	holiday = date
	if (name == "Labour Day") && (holiday).isSaturday() {
		return (holiday).next("monday")
	}
	if (name == "Boxing Day") && (holiday).isMonday() {
		return (holiday).next("tuesday")
	}
	return Date{}
}
