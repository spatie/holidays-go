package holidays

import (
	"fmt"
)

type azerbaijanRules struct{ ruleContext }

func (c azerbaijanRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Yeni il", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Beynəlxalq Qadınlar günü", parseRuleDate(fmt.Sprint(year, "-03-08")), National, ""),
		makeHoliday("Novruz bayramı", parseRuleDate(fmt.Sprint(year, "-03-20")), National, ""),
		makeHoliday("Faşizm üzərində qələbə günü", parseRuleDate(fmt.Sprint(year, "-05-09")), National, ""),
		makeHoliday("Müstəqillik Günü", parseRuleDate(fmt.Sprint(year, "-05-28")), National, ""),
		makeHoliday("Azərbaycan xalqının milli qurtuluş günü", parseRuleDate(fmt.Sprint(year, "-06-15")), National, ""),
		makeHoliday("Azərbaycan Respublikasının Silahlı Qüvvələri günü", parseRuleDate(fmt.Sprint(year, "-06-26")), National, ""),
		makeHoliday("Müstəqilliyin bərpası günü", parseRuleDate(fmt.Sprint(year, "-10-18")), National, ""),
		makeHoliday("Zəfər Günü", parseRuleDate(fmt.Sprint(year, "-11-08")), National, ""),
		makeHoliday("Azərbaycan Respublikasının Dövlət bayrağı günü", parseRuleDate(fmt.Sprint(year, "-11-09")), National, ""),
		makeHoliday("Dünya azərbaycanlılarının həmrəyliyi günü", parseRuleDate(fmt.Sprint(year, "-12-31")), National, "")}, c.variableHolidays(year))
}
func (c azerbaijanRules) variableHolidays(year int) []Holiday {

	return []Holiday{}
}
