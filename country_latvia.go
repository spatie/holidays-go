package holidays

import (
	"fmt"
)

type latviaRules struct{ ruleContext }

func (c latviaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Jaunais gads", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Darba svētki", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Latvijas Republikas Neatkarības deklarācijas pasludināšanas diena", parseRuleDate(fmt.Sprint(year, "-05-04")), National, ""),
		makeHoliday("Līgo diena", parseRuleDate(fmt.Sprint(year, "-06-23")), National, ""),
		makeHoliday("Jāņu diena", parseRuleDate(fmt.Sprint(year, "-06-24")), National, ""),
		makeHoliday("Latvijas Republikas proklamēšanas diena", parseRuleDate(fmt.Sprint(year, "-11-18")), National, ""),
		makeHoliday("Ziemassvētku vakars", parseRuleDate(fmt.Sprint(year, "-12-24")), National, ""),
		makeHoliday("Pirmie Ziemassvētki", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Otrie Ziemassvētki", parseRuleDate(fmt.Sprint(year, "-12-26")), National, ""),
		makeHoliday("Vecgada vakars", parseRuleDate(fmt.Sprint(year, "-12-31")), National, "")}, c.variableHolidays(year), c.observedHolidays(year))
}
func (c latviaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Lielā Piektdiena", (easter).subDays(2), National, ""),
		makeHoliday("Pirmās Lieldienas", easter, National, ""),
		makeHoliday("Otrās Lieldienas", (easter).addDay(), National, "")}
}
func (c latviaRules) observedHolidays(year int) []Holiday {
	var holidays map[string]Date

	var result []Holiday

	var observedDay Date

	holidays = map[string]Date{"Latvijas Republikas Neatkarības deklarācijas pasludināšanas diena": ruleDate(year, 5, 4),
		"Latvijas Republikas proklamēšanas diena": ruleDate(year, 11, 18)}
	result = []Holiday{}
	for name, date := range holidays {
		observedDay = c.weekendToNextMonday(date)
		if !(observedDay).IsZero() {
			if name == "Latvijas Republikas Neatkarības deklarācijas pasludināšanas diena" {
				result = append(result, makeHoliday("Pārceltā 4. maija brīvdiena", observedDay, National, ""))
			}
			if name == "Latvijas Republikas proklamēšanas diena" {
				result = append(result, makeHoliday("Pārceltā 18. novembra brīvdiena", observedDay, National, ""))
			}
		}
	}
	return result
}
