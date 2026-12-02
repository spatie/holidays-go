package holidays

import (
	"fmt"
)

type italyRules struct{ ruleContext }

func (c italyRules) allHolidays(year int) []Holiday {

	return concat(concat([]Holiday{makeHoliday("Capodanno", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""), makeHoliday("Epifania", parseRuleDate(fmt.Sprint(year, "-01-06")), National, ""), makeHoliday("Festa della Liberazione", parseRuleDate(fmt.Sprint(year, "-04-25")), National, ""), makeHoliday("Festa dei Lavoratori", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""), makeHoliday("Festa della Repubblica", parseRuleDate(fmt.Sprint(year, "-06-02")), National, ""), makeHoliday("Assunzione di Maria", parseRuleDate(fmt.Sprint(year, "-08-15")), National, "")}, c.saintFrancis(year), []Holiday{makeHoliday("Ognissanti", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""), makeHoliday("Immacolata Concezione", parseRuleDate(fmt.Sprint(year, "-12-08")), National, ""), makeHoliday("Natale", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""), makeHoliday("Santo Stefano", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}), c.variableHolidays(year))
}
func (c italyRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Lunedì di Pasqua", (easter).addDay(), National, "")}
}
func (c italyRules) saintFrancis(year int) []Holiday {

	if ((year >= 1939) && (year <= 1976)) || (year >= 2026) {
		return []Holiday{makeHoliday("San Francesco", parseRuleDate(fmt.Sprint(year, "-10-04")), National, "")}
	}
	return []Holiday{}
}
