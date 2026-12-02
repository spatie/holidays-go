package holidays

import (
	"fmt"
)

type ghanaRules struct{ ruleContext }

func (c ghanaRules) allHolidays(year int) []Holiday {

	return concat(c.observedHolidays(year), c.variableHolidays(year))
}
func (c ghanaRules) observedHolidays(year int) []Holiday {
	var holidays map[string]Date

	var result []Holiday

	var observedDay Date

	holidays = map[string]Date{"New Year's Day": ruleDate(year, 1, 1),
		"Constitution Day": ruleDate(year, 1, 7),
		"Independence Day": ruleDate(year, 3, 6),
		"May Day":          ruleDate(year, 5, 1),
		"Founder's Day":    ruleDate(year, 9, 21),
		"Christmas Day":    ruleDate(year, 12, 25),
		"Boxing Day":       ruleDate(year, 12, 26)}
	result = []Holiday{}
	for name, date := range holidays {
		observedDay = func() Date {
			switch name {
			case "Christmas Day":
				return c.observedChristmasDay(date)
			case "Boxing Day":
				return c.observedBoxingDay(date)
			default:
				return c.dayToNextFridayOrMonday(date, year)
			}
		}()
		if !(observedDay).IsZero() {
			result = append(result, makeHoliday(name, observedDay, National, ""))
		} else {
			result = append(result, makeHoliday(name, date, National, ""))
		}
	}
	return result
}
func (c ghanaRules) observed(date string, year int) Date {
	var holiday Date

	holiday = c.createDate("Y-m-d", fmt.Sprint(year, "-", date))
	if (holiday).isWeekend() {
		return (holiday).next("monday")
	}
	return holiday
}
func (c ghanaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Farmers Day", parseRuleDate(fmt.Sprint("first friday of December ", year)), National, ""),
		makeHoliday("Good Friday", (easter).subDays(2), National, ""),
		makeHoliday("Easter Monday", (easter).addDay(), National, "")}
}
func (c ghanaRules) dayToNextFridayOrMonday(date Date, year int) Date {
	var christmasDay Date

	var boxingDay Date

	var newYearDay Date

	christmasDay = parseRuleDate(fmt.Sprint(year, "-12-25"))
	boxingDay = parseRuleDate(fmt.Sprint(year, "-12-26"))
	newYearDay = parseRuleDate(fmt.Sprint(year, "-01-01"))
	if false {
		date = c.createDate("Y-m-d", fmt.Sprint(year, "-", date))
	}
	if ((date).isSameDay(christmasDay) || (date).isSameDay(boxingDay)) || (date).isSameDay(newYearDay) {
		return date
	}
	if (date).isWeekend() {
		return (date).next("monday")
	}
	if (date).isWeekday() && !((date).isFriday()) {
		return (date).next("friday")
	}
	return Date{}
}
