package holidays

import (
	"fmt"
)

type lithuaniaRules struct{ ruleContext }

func (c lithuaniaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Naujieji metai", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Lietuvos valstybės atkūrimo diena", parseRuleDate(fmt.Sprint(year, "-02-16")), National, ""),
		makeHoliday("Nepriklausomybės atkūrimo diena", parseRuleDate(fmt.Sprint(year, "-03-11")), National, ""),
		makeHoliday("Tarptautinė darbo diena", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Joninės", parseRuleDate(fmt.Sprint(year, "-06-24")), National, ""),
		makeHoliday("Karaliaus Mindaugo karūnavimo diena", parseRuleDate(fmt.Sprint(year, "-07-06")), National, ""),
		makeHoliday("Žolinė", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Visų šventųjų diena", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Vėlinės", parseRuleDate(fmt.Sprint(year, "-11-02")), National, ""),
		makeHoliday("Šv. Kūčios", parseRuleDate(fmt.Sprint(year, "-12-24")), National, ""),
		makeHoliday("Šv. Kalėdos", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Šv. Kalėdų antroji diena", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c lithuaniaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Velykos", easter, National, ""),
		makeHoliday("Velykų antroji diena", (easter).addDay(), National, "")}
}
