package holidays

import (
	"fmt"
)

type finlandRules struct{ ruleContext }

func (c finlandRules) allHolidays(year int) []Holiday {

	return concat(c.fixedHolidays(year), c.variableHolidays(year))
}
func (c finlandRules) fixedHolidays(year int) []Holiday {

	return []Holiday{makeHoliday("Uudenvuodenpäivä", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Loppiainen", parseRuleDate(fmt.Sprint(year, "-01-06")), National, ""),
		makeHoliday("Vappu", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Itsenäisyyspäivä", parseRuleDate(fmt.Sprint(year, "-12-06")), National, ""),
		makeHoliday("Joulupäivä", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Tapaninpäivä", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}
}
func (c finlandRules) variableHolidays(year int) []Holiday {
	var easter Date

	var midsummerDay Date

	easter = c.easter(year)
	midsummerDay = (ruleDate(year, 6, 20)).next(6)
	return []Holiday{makeHoliday("Pitkäperjantai", (easter).subDays(2), National, ""),
		makeHoliday("Pääsiäispäivä", easter, National, ""),
		makeHoliday("Toinen pääsiäispäivä", (easter).addDay(), National, ""),
		makeHoliday("Helatorstai", (easter).addDays(39), National, ""),
		makeHoliday("Helluntaipäivä", (easter).addDays(49), National, ""),
		makeHoliday("Juhannuspäivä", func() Date {
			if (midsummerDay).Day() > 26 {
				return (midsummerDay).subWeek()
			}
			return midsummerDay
		}(), National, ""),
		makeHoliday("Pyhäinpäivä", (ruleDate(year, 10, 31)).next(6), National, "")}
}
