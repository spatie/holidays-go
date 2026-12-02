package holidays

import (
	"fmt"
)

type bulgariaRules struct{ ruleContext }

func (c bulgariaRules) allHolidays(year int) []Holiday {
	var fixedHolidays []Holiday

	fixedHolidays = c.fixedHolidays(year)
	return concat(fixedHolidays, c.substituteHolidays(fixedHolidays), c.variableHolidays(year))
}
func (c bulgariaRules) fixedHolidays(year int) []Holiday {

	return []Holiday{makeHoliday("Нова година", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Ден на Освобождението на България от османско иго", parseRuleDate(fmt.Sprint(year, "-03-03")), National, ""),
		makeHoliday("Ден на труда и на международната работническа солидарност", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Гергьовден, Ден на храбростта и Българската армия", parseRuleDate(fmt.Sprint(year, "-05-06")), National, ""),
		makeHoliday("Ден на светите братя Кирил и Методий, на българската азбука, просвета и култура и на славянската книжовност", parseRuleDate(fmt.Sprint(year, "-05-24")), National, ""),
		makeHoliday("Ден на Съединението", parseRuleDate(fmt.Sprint(year, "-09-06")), National, ""),
		makeHoliday("Ден на Независимостта на България", parseRuleDate(fmt.Sprint(year, "-09-22")), National, ""),
		makeHoliday("Бъдни вечер", parseRuleDate(fmt.Sprint(year, "-12-24")), National, ""),
		makeHoliday("Рождество Христово", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Вторият ден на Рождество Христово", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}
}
func (c bulgariaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.orthodoxEaster(year)
	return []Holiday{makeHoliday("Разпети петък", (easter).subDays(2), National, ""),
		makeHoliday("Велика събота", (easter).subDay(), National, ""),
		makeHoliday("Великден", easter, National, ""),
		makeHoliday("Вторият ден на Великден", (easter).addDay(), National, "")}
}
