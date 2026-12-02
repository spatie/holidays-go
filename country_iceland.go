package holidays

import (
	"fmt"
)

type icelandRules struct{ ruleContext }

func (c icelandRules) allHolidays(year int) []Holiday {

	return concat(c.fixedHolidays(year), c.variableHolidays(year))
}
func (c icelandRules) fixedHolidays(year int) []Holiday {

	return []Holiday{makeHoliday("Nýársdagur", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Verkalýðsdagurinn", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Þjóðhátíðardagurinn", parseRuleDate(fmt.Sprint(year, "-06-17")), National, ""),
		makeHoliday("Jóladagur", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Annar í jólum", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}
}
func (c icelandRules) variableHolidays(year int) []Holiday {
	var easter Date

	var firstDayOfSummer Date

	var commerceDay Date

	easter = c.easter(year)
	firstDayOfSummer = (ruleDate(year, 4, 19)).next(4)
	if (firstDayOfSummer).Day() > 25 {
		firstDayOfSummer = (firstDayOfSummer).subWeek()
	}
	commerceDay = ruleDate(year, 8, 1)
	if (commerceDay).weekday() != 1 {
		commerceDay = (commerceDay).next(1)
	}
	return []Holiday{makeHoliday("Skírdagur", (easter).subDays(3), National, ""),
		makeHoliday("Föstudagurinn langi", (easter).subDays(2), National, ""),
		makeHoliday("Páskadagur", easter, National, ""),
		makeHoliday("Annar í páskum", (easter).addDay(), National, ""),
		makeHoliday("Sumardagurinn fyrsti", firstDayOfSummer, National, ""),
		makeHoliday("Uppstigningardagur", (easter).addDays(39), National, ""),
		makeHoliday("Hvítasunnudagur", (easter).addDays(49), National, ""),
		makeHoliday("Annar í hvítasunnu", (easter).addDays(50), National, ""),
		makeHoliday("Frídagur verslunarmanna", commerceDay, National, "")}
}
