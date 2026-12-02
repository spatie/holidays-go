package holidays

import (
	"fmt"
)

type kosovoRules struct{ ruleContext }

func (c kosovoRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Viti i Ri", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Krishtlindjet ortodokse", parseRuleDate(fmt.Sprint(year, "-01-07")), National, ""),
		makeHoliday("Dita Ndërkombëtare e Punës", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Dita e Evropës", parseRuleDate(fmt.Sprint(year, "-05-09")), National, ""),
		makeHoliday("Krishtlindjet Katolike", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c kosovoRules) variableHolidays(year int) []Holiday {
	var holidays []Holiday

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("Pashkët Katolike", c.easter(year), National, ""))
	holidays = append(holidays, makeHoliday("Pashkët Ortodokse", c.orthodoxEaster(year), National, ""))
	if year >= 2008 {
		holidays = append(holidays, makeHoliday("Dita e Pavarësisë së Republikës së Kosovës", parseRuleDate(fmt.Sprint(year, "-02-17")), National, ""))
		holidays = append(holidays, makeHoliday("Dita e Kushtetutës së Republikës së Kosovës", parseRuleDate(fmt.Sprint(year, "-04-09")), National, ""))
	}
	return holidays
}
