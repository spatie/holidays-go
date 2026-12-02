package holidays

import (
	"fmt"
)

type belarusRules struct{ ruleContext }

func (c belarusRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Новы год", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Новы год (другі дзень)", parseRuleDate(fmt.Sprint(year, "-01-02")), National, ""),
		makeHoliday("Нараджэнне Хрыстова (праваслаўнае Раство)", parseRuleDate(fmt.Sprint(year, "-01-07")), National, ""),
		makeHoliday("Дзень жанчын", parseRuleDate(fmt.Sprint(year, "-03-08")), National, ""),
		makeHoliday("Свята працы", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Дзень Перамогі", parseRuleDate(fmt.Sprint(year, "-05-09")), National, ""),
		makeHoliday("Дзень Незалежнасці", parseRuleDate(fmt.Sprint(year, "-07-03")), National, ""),
		makeHoliday("Дзень Кастрычніцкай рэвалюцыі", parseRuleDate(fmt.Sprint(year, "-11-07")), National, ""),
		makeHoliday("Нараджэнне Хрыстова (каталіцкае Раство)", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c belarusRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.orthodoxEaster(year)
	return []Holiday{makeHoliday("Радаўніца", (easter).addDays(9), National, "")}
}
