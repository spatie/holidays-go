package holidays

import (
	"fmt"
)

type montenegroRules struct{ ruleContext }

func (c montenegroRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Nova godina - prvi dan", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Nova godina - drugi dan", parseRuleDate(fmt.Sprint(year, "-01-02")), National, ""),
		makeHoliday("Badnji dan", parseRuleDate(fmt.Sprint(year, "-01-06")), National, ""),
		makeHoliday("Božić - prvi dan", parseRuleDate(fmt.Sprint(year, "-01-07")), National, ""),
		makeHoliday("Božić - drugi dan", parseRuleDate(fmt.Sprint(year, "-01-08")), National, ""),
		makeHoliday("Praznik rada - prvi dan", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Praznik rada - drugi dan", parseRuleDate(fmt.Sprint(year, "-05-02")), National, ""),
		makeHoliday("Dan nezavisnosti - prvi dan", parseRuleDate(fmt.Sprint(year, "-05-21")), National, ""),
		makeHoliday("Dan nezavisnosti - drugi dan", parseRuleDate(fmt.Sprint(year, "-05-22")), National, ""),
		makeHoliday("Dan državnosti - prvi dan", parseRuleDate(fmt.Sprint(year, "-07-13")), National, ""),
		makeHoliday("Dan državnosti - drugi dan", parseRuleDate(fmt.Sprint(year, "-07-14")), National, ""),
		makeHoliday("Njegošev dan - prvi dan", parseRuleDate(fmt.Sprint(year, "-11-13")), National, ""),
		makeHoliday("Njegošev dan - drugi dan", parseRuleDate(fmt.Sprint(year, "-11-14")), National, "")}, c.variableHolidays(year))
}
func (c montenegroRules) variableHolidays(year int) []Holiday {
	var orthodoxEaster Date

	orthodoxEaster = c.orthodoxEaster(year)
	return []Holiday{makeHoliday("Vaskrs", orthodoxEaster, National, ""),
		makeHoliday("Vaskršnji ponedjeljak", (orthodoxEaster).addDay(), National, ""),
		makeHoliday("Veliki petak", (orthodoxEaster).subDays(2), National, "")}
}
