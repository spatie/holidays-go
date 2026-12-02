package holidays

import (
	"fmt"
)

type koreaRules struct{ ruleContext }

func (c koreaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("신정", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("3ㆍ1절", parseRuleDate(fmt.Sprint(year, "-03-01")), National, ""),
		makeHoliday("어린이날", parseRuleDate(fmt.Sprint(year, "-05-05")), National, ""),
		makeHoliday("현충일", parseRuleDate(fmt.Sprint(year, "-06-06")), National, ""),
		makeHoliday("광복절", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("개천절", parseRuleDate(fmt.Sprint(year, "-10-03")), National, ""),
		makeHoliday("한글날", parseRuleDate(fmt.Sprint(year, "-10-09")), National, ""),
		makeHoliday("크리스마스", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c koreaRules) variableHolidays(year int) []Holiday {

	return concat(c.getLunarNewYearHoliday(year), c.getLunarBuddhasBirthday(year), c.getLunarChuseok(year))
}
func (c koreaRules) getLunarNewYearHoliday(year int) []Holiday {
	var firstOfJanInChineseCalendar Date

	firstOfJanInChineseCalendar = c.chineseToGregorianDate("01-01", year)
	return []Holiday{makeHoliday("설날 연휴 1", (firstOfJanInChineseCalendar).subDay(), National, ""),
		makeHoliday("설날", firstOfJanInChineseCalendar, National, ""),
		makeHoliday("설날 연휴 2", (firstOfJanInChineseCalendar).addDay(), National, "")}
}
func (c koreaRules) getLunarBuddhasBirthday(year int) []Holiday {
	var BuddhasBirthdayInChineseCalendar Date

	BuddhasBirthdayInChineseCalendar = c.chineseToGregorianDate("04-08", year)
	return []Holiday{makeHoliday("부처님 오신날", BuddhasBirthdayInChineseCalendar, National, "")}
}
func (c koreaRules) getLunarChuseok(year int) []Holiday {
	var chuseokInChineseCalendar Date

	chuseokInChineseCalendar = c.chineseToGregorianDate("08-15", year)
	return []Holiday{makeHoliday("추석 연휴 1", (chuseokInChineseCalendar).subDay(), National, ""),
		makeHoliday("추석", chuseokInChineseCalendar, National, ""),
		makeHoliday("추석 연휴 2", (chuseokInChineseCalendar).addDay(), National, "")}
}
