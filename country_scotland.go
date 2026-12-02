package holidays

import (
	"fmt"
)

type scotlandRules struct{ ruleContext }

func (c scotlandRules) allHolidays(year int) []Holiday {

	return concat(c.observedHolidays(year), c.earlyMayBankHoliday(year), c.variableHolidays(year), c.oneOffHolidays(year))
}
func (c scotlandRules) observedHolidays(year int) []Holiday {
	var holidays map[string]Date

	var result []Holiday

	var observedDay Date

	holidays = map[string]Date{"New Year's Day": ruleDate(year, 1, 1),
		"2nd January":     ruleDate(year, 1, 2),
		"St Andrew's Day": ruleDate(year, 11, 30),
		"Christmas Day":   ruleDate(year, 12, 25),
		"Boxing Day":      ruleDate(year, 12, 26)}
	result = []Holiday{}
	for name, date := range holidays {
		observedDay = func() Date {
			switch name {
			case "2nd January":
				return c.secondOfJanuary(year)
			case "Christmas Day":
				return c.observedChristmasDay(date)
			case "Boxing Day":
				return c.observedBoxingDay(date)
			default:
				return c.weekendToNextMonday(date)
			}
		}()
		if !(observedDay).IsZero() {
			result = append(result, makeHoliday(fmt.Sprint(name, " (substitute day)"), observedDay, National, ""))
		} else {
			result = append(result, makeHoliday(name, date, National, ""))
		}
	}
	return result
}
func (c scotlandRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Good Friday", (easter).subDays(2), National, ""),
		makeHoliday("Spring bank holiday", parseRuleDate(fmt.Sprint("last monday of may ", year)), National, ""),
		makeHoliday("Summer bank holiday", parseRuleDate(fmt.Sprint("first monday of august ", year)), National, "")}
}
func (c scotlandRules) secondOfJanuary(year int) Date {
	var newYearsDay Date

	var secondOfJanuary Date

	newYearsDay = parseRuleDate(fmt.Sprint(year, "-01-01"))
	secondOfJanuary = (newYearsDay).addDay()
	return func() Date {
		switch (newYearsDay).dayName() {
		case "Friday":
			return (secondOfJanuary).next("monday")
		case "Saturday", "Sunday":
			return (secondOfJanuary).next("tuesday")
		default:
			return Date{}
		}
	}()
}
func (c scotlandRules) earlyMayBankHoliday(year int) []Holiday {
	return (walesRules{c.ruleContext}).earlyMayBankHoliday(year)
}
func (c scotlandRules) oneOffHolidays(year int) []Holiday {
	return (walesRules{c.ruleContext}).oneOffHolidays(year)
}
