package holidays

import (
	"fmt"
)

type southAfricaRules struct{ ruleContext }

func (c southAfricaRules) allHolidays(year int) []Holiday {
	var holidays map[string]Date

	var result []Holiday

	var observedDay Date

	holidays = map[string]Date{"New Year's Day": ruleDate(year, 1, 1),
		"Human Rights Day":      ruleDate(year, 3, 21),
		"Freedom Day":           ruleDate(year, 4, 27),
		"Workers' Day":          ruleDate(year, 5, 1),
		"Youth Day":             ruleDate(year, 6, 16),
		"National Women's Day":  ruleDate(year, 8, 9),
		"Heritage Day":          ruleDate(year, 9, 24),
		"Day of Reconciliation": ruleDate(year, 12, 16),
		"Christmas Day":         ruleDate(year, 12, 25),
		"Day of Goodwill":       ruleDate(year, 12, 26)}
	result = []Holiday{}
	for name, date := range holidays {
		result = append(result, makeHoliday(name, date, National, ""))
		observedDay = c.sundayToNextMonday(date)
		if !(observedDay).IsZero() {
			result = append(result, makeHoliday(fmt.Sprint(name, " Observed"), observedDay, National, ""))
		}
	}
	return concat(result, c.variableHolidays(year))
}
func (c southAfricaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Good Friday", (easter).subDays(2), National, ""),
		makeHoliday("Family Day", (easter).addDay(), National, "")}
}
