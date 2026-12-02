package holidays

import (
	"fmt"
)

type serbiaRules struct{ ruleContext }

func (c serbiaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Nova godina - prvi dan", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Nova godina - drugi dan", parseRuleDate(fmt.Sprint(year, "-01-02")), National, ""),
		makeHoliday("Božić", parseRuleDate(fmt.Sprint(year, "-01-07")), National, ""),
		makeHoliday("Dan državnosti - prvi dan", parseRuleDate(fmt.Sprint(year, "-02-15")), National, ""),
		makeHoliday("Dan državnosti - drugi dan", parseRuleDate(fmt.Sprint(year, "-02-16")), National, ""),
		makeHoliday("Praznik rada - prvi dan", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Praznik rada - drugi dan", parseRuleDate(fmt.Sprint(year, "-05-02")), National, ""),
		makeHoliday("Dan primirja u Prvom svetskom ratu", parseRuleDate(fmt.Sprint(year, "-11-11")), National, "")}, c.variableHolidays(year))
}
func (c serbiaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.orthodoxEaster(year)
	return []Holiday{makeHoliday("Veliki petak", (easter).subDays(2), National, ""),
		makeHoliday("Vaskrs", easter, National, ""),
		makeHoliday("Vaskršnji ponedeljak", (easter).addDay(), National, "")}
}
