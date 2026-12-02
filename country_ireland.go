package holidays

import (
	"fmt"
)

type irelandRules struct{ ruleContext }

func (c irelandRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("New Year's Day", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Saint Patrick's Day", parseRuleDate(fmt.Sprint(year, "-03-17")), National, ""),
		makeHoliday("Christmas Day", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Saint Stephen's Day", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c irelandRules) variableHolidays(year int) []Holiday {
	var variableHolidays []Holiday

	var stBrigidsDay Date

	variableHolidays = []Holiday{makeHoliday("Easter Monday", (c.easter(year)).addDay(), National, ""),
		makeHoliday("May Public Holiday", parseRuleDate(fmt.Sprint("first monday of May ", year)), National, ""),
		makeHoliday("June Public Holiday", parseRuleDate(fmt.Sprint("first monday of June ", year)), National, ""),
		makeHoliday("August Public Holiday", parseRuleDate(fmt.Sprint("first monday of August ", year)), National, ""),
		makeHoliday("October Public Holiday", parseRuleDate(fmt.Sprint("last monday of October ", year)), National, "")}
	if year >= 2023 {
		stBrigidsDay = parseRuleDate(fmt.Sprint(year, "-02-01"))
		if !((stBrigidsDay).isFriday()) {
			stBrigidsDay = parseRuleDate(fmt.Sprint("first monday of February ", year))
		}
		variableHolidays = append(variableHolidays, makeHoliday("St Brigid's Day", stBrigidsDay, National, ""))
	}
	return variableHolidays
}
