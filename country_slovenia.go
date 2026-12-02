package holidays

import (
	"fmt"
)

type sloveniaRules struct{ ruleContext }

func (c sloveniaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Novo leto", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Novo leto 2", parseRuleDate(fmt.Sprint(year, "-01-02")), National, ""),
		makeHoliday("Prešernov dan, slovenski kulturni praznik", parseRuleDate(fmt.Sprint(year, "-02-08")), National, ""),
		makeHoliday("Dan upora proti okupatorju", parseRuleDate(fmt.Sprint(year, "-04-27")), National, ""),
		makeHoliday("Praznik dela", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Praznik dela 2", parseRuleDate(fmt.Sprint(year, "-05-02")), National, ""),
		makeHoliday("Dan državnosti", parseRuleDate(fmt.Sprint(year, "-06-25")), National, ""),
		makeHoliday("Marijino vnebovzetje", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Dan reformacije", parseRuleDate(fmt.Sprint(year, "-10-31")), National, ""),
		makeHoliday("Dan spomina na mrtve", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Božič", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Dan samostojnosti in enotnosti", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c sloveniaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Velikonočna nedelja", easter, National, ""),
		makeHoliday("Velikonočni ponedeljek", (easter).addDay(), National, ""),
		makeHoliday("Binkoštna nedelja", (easter).addDays(49), National, "")}
}
