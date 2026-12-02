package holidays

import (
	"fmt"
)

type ukraineRules struct{ ruleContext }

func (c ukraineRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Новий Рік", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Міжнародний жіночий день", parseRuleDate(fmt.Sprint(year, "-03-08")), National, ""),
		makeHoliday("День праці", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("День пам'яті та перемоги над нацизмом у Другій світовій війні 1939 – 1945 років", parseRuleDate(fmt.Sprint(year, "-05-08")), National, ""),
		makeHoliday("День Конституції України", parseRuleDate(fmt.Sprint(year, "-06-28")), National, ""),
		makeHoliday("День Української Державності", parseRuleDate(fmt.Sprint(year, "-07-15")), National, ""),
		makeHoliday("День Незалежності України", parseRuleDate(fmt.Sprint(year, "-08-24")), National, ""),
		makeHoliday("День захисників і захисниць України", parseRuleDate(fmt.Sprint(year, "-10-01")), National, ""),
		makeHoliday("Різдво Христове", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c ukraineRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.orthodoxEaster(year)
	return []Holiday{makeHoliday("Великодній Понеділок", (easter).addDay(), National, ""),
		makeHoliday("Трійця", (easter).addDays(50), National, "")}
}
