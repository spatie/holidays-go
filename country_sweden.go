package holidays

import (
	"fmt"
)

type swedenRules struct{ ruleContext }

func (c swedenRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Nyårsdagen", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Trettondedag jul", parseRuleDate(fmt.Sprint(year, "-01-06")), National, ""),
		makeHoliday("Första maj", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Nationaldagen", parseRuleDate(fmt.Sprint(year, "-06-06")), National, ""),
		makeHoliday("Juldagen", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Annandag jul", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c swedenRules) variableHolidays(year int) []Holiday {
	var easter Date

	var midsummerDay Date

	var halloween Date

	easter = c.easter(year)
	midsummerDay = c.createDate("Y-m-d", fmt.Sprint(year, "-06-20"))
	if !((midsummerDay).isSaturday()) {
		midsummerDay = (midsummerDay).next(6)
	}
	halloween = c.createDate("Y-m-d", fmt.Sprint(year, "-10-31"))
	if !((halloween).isSaturday()) {
		halloween = (halloween).next(6)
	}
	return []Holiday{makeHoliday("Långfredagen", (easter).subDays(2), National, ""),
		makeHoliday("Påskdagen", easter, National, ""),
		makeHoliday("Annandag påsk", (easter).addDay(), National, ""),
		makeHoliday("Kristi himmelsfärdsdag", (easter).addDays(39), National, ""),
		makeHoliday("Pingstdagen", (easter).addDays(49), National, ""),
		makeHoliday("Midsommardagen", func() Date {
			if (midsummerDay).Day() > 26 {
				return (midsummerDay).subWeek()
			}
			return midsummerDay
		}(), National, ""),
		makeHoliday("Alla helgons dag", halloween, National, "")}
}
