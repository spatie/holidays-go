package holidays

import (
	"fmt"
)

type kenyaRules struct{ ruleContext }

func (c kenyaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("New Year's Day", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Labour day", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Madaraka Day", parseRuleDate(fmt.Sprint(year, "-06-01")), National, ""),
		makeHoliday(c.getOctober10HolidayName(year), parseRuleDate(fmt.Sprint(year, "-10-10")), National, ""),
		makeHoliday("Mashujaa Day", parseRuleDate(fmt.Sprint(year, "-10-20")), National, ""),
		makeHoliday("Jamhuri Day", parseRuleDate(fmt.Sprint(year, "-12-01")), National, ""),
		makeHoliday("Christmas", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Boxing Day", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c kenyaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Good Friday", (easter).subDays(2), National, ""),
		makeHoliday("Easter Monday", (easter).addDay(), National, "")}
}
func (c kenyaRules) getOctober10HolidayName(year int) string {

	return func() string {
		switch true {
		case (year >= 2024):
			return "Mazingira Day"
		case (year >= 2022):
			return "Utamaduni Day"
		case (year >= 2019):
			return "Huduma Day"
		default:
			return "Moi Day"
		}
	}()
}
