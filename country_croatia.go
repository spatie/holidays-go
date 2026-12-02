package holidays

import (
	"fmt"
)

type croatiaRules struct{ ruleContext }

func (c croatiaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Nova godina", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Bogojavljenje ili Sveta tri kralja", parseRuleDate(fmt.Sprint(year, "-01-06")), National, ""),
		makeHoliday("Praznik rada", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Dan državnosti", parseRuleDate(fmt.Sprint(year, "-05-30")), National, ""),
		makeHoliday("Dan antifašističke borbe", parseRuleDate(fmt.Sprint(year, "-06-22")), National, ""),
		makeHoliday("Dan pobjede i domovinske zahvalnosti i Dan hrvatskih branitelja", parseRuleDate(fmt.Sprint(year, "-08-05")), National, ""),
		makeHoliday("Velika Gospa", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Svi sveti", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Dan sjećanja na žrtve Domovinskog rata i Dan sjećanja na žrtvu Vukovara i Škabrnje", parseRuleDate(fmt.Sprint(year, "-11-18")), National, ""),
		makeHoliday("Božić", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Sveti Stjepan", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c croatiaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Uskrs", easter, National, ""),
		makeHoliday("Uskrsni ponedjeljak", (easter).addDay(), National, ""),
		makeHoliday("Tijelovo", (easter).addDays(60), National, "")}
}
