package holidays

import (
	"fmt"
)

type belgiumRules struct{ ruleContext }

func (c belgiumRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Nieuwjaar", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Dag van de Arbeid", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Nationale Feestdag", parseRuleDate(fmt.Sprint(year, "-07-21")), National, ""),
		makeHoliday("OLV Hemelvaart", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Allerheiligen", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Wapenstilstand", parseRuleDate(fmt.Sprint(year, "-11-11")), National, ""),
		makeHoliday("Kerstmis", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c belgiumRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Paasmaandag", (easter).addDay(), National, ""),
		makeHoliday("OLH Hemelvaart", (easter).addDays(39), National, ""),
		makeHoliday("Pinkstermaandag", (easter).addDays(50), National, "")}
}
