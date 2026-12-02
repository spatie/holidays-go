package holidays

import (
	"fmt"
)

type unitedStatesRules struct{ ruleContext }

func (c unitedStatesRules) allHolidays(year int) []Holiday {
	var holidays []Holiday

	holidays = concat(c.fixedHolidays(year), c.variableHolidays(year))
	if year >= 2021 {
		holidays = append(holidays, makeHoliday("Juneteenth National Independence Day", c.observed(fmt.Sprint(year, "-06-19")), National, ""))
	}
	return holidays
}
func (c unitedStatesRules) fixedHolidays(year int) []Holiday {

	return []Holiday{makeHoliday("New Year's Day", c.observed(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Independence Day", c.observed(fmt.Sprint(year, "-07-04")), National, ""),
		makeHoliday("Veterans Day", c.observed(fmt.Sprint(year, "-11-11")), National, ""),
		makeHoliday("Christmas", c.observed(fmt.Sprint(year, "-12-25")), National, "")}
}
func (c unitedStatesRules) variableHolidays(year int) []Holiday {

	return []Holiday{makeHoliday("Martin Luther King Day", parseRuleDate(fmt.Sprint("third monday of January ", year)), National, ""),
		makeHoliday("Presidents' Day", parseRuleDate(fmt.Sprint("third monday of February ", year)), National, ""),
		makeHoliday("Memorial Day", parseRuleDate(fmt.Sprint("last monday of May ", year)), National, ""),
		makeHoliday("Labor Day", parseRuleDate(fmt.Sprint("first monday of September ", year)), National, ""),
		makeHoliday("Columbus Day", parseRuleDate(fmt.Sprint("second monday of October ", year)), National, ""),
		makeHoliday("Thanksgiving", parseRuleDate(fmt.Sprint("fourth thursday of November ", year)), National, "")}
}
func (c unitedStatesRules) observed(dateString string) Date {
	var date Date

	date = parseRuleDate(dateString)
	return func() Date {
		switch (date).weekday() {
		case 6:
			return (date).subDay()
		case 0:
			return (date).addDay()
		default:
			return date
		}
	}()
}
