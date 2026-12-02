package holidays

import (
	"fmt"
)

type slovakiaRules struct{ ruleContext }

func (c slovakiaRules) allHolidays(year int) []Holiday {
	var holidays []Holiday

	holidays = concat([]Holiday{makeHoliday("Deň vzniku Slovenskej republiky", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Zjavenie Pána (Traja králi)", parseRuleDate(fmt.Sprint(year, "-01-06")), National, ""),
		makeHoliday("Sviatok práce", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Deň víťazstva nad fašizmom", parseRuleDate(fmt.Sprint(year, "-05-08")), National, ""),
		makeHoliday("Sviatok svätého Cyrila a Metoda", parseRuleDate(fmt.Sprint(year, "-07-05")), National, ""),
		makeHoliday("Výročie Slovenského národného povstania", parseRuleDate(fmt.Sprint(year, "-08-29")), National, ""),
		makeHoliday("Sedembolestná Panna Mária", parseRuleDate(fmt.Sprint(year, "-09-15")), National, ""),
		makeHoliday("Sviatok všetkých svätých", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Deň boja za slobodu a demokraciu", parseRuleDate(fmt.Sprint(year, "-11-17")), National, ""),
		makeHoliday("Štedrý deň", parseRuleDate(fmt.Sprint(year, "-12-24")), National, ""),
		makeHoliday("Prvý sviatok vianočný", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Druhý sviatok vianočný", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
	if year == 2018 {
		holidays = append(holidays, makeHoliday("Výročie Deklarácie slovenského národa", parseRuleDate(fmt.Sprint(year, "-10-30")), National, ""))
	}
	if year < 2024 {
		holidays = append(holidays, makeHoliday("Deň Ústavy Slovenskej republiky", parseRuleDate(fmt.Sprint(year, "-09-01")), National, ""))
	}
	if year > 2024 {
		holidays = filterSlice(holidays, func(holiday Holiday) bool { return (holiday.Name != "Deň boja za slobodu a demokraciu") })
	}
	return holidays
}
func (c slovakiaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Veľkonočný pondelok", (easter).addDay(), National, ""),
		makeHoliday("Veľký piatok", (easter).subDays(2), National, "")}
}
