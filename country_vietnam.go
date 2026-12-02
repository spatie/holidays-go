package holidays

import (
	"fmt"
)

type vietnamRules struct{ ruleContext }

func (c vietnamRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Tết Dương Lịch", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Ngày Giải Phóng Miền Nam, Thống Nhất Đất Nước", parseRuleDate(fmt.Sprint(year, "-04-30")), National, ""),
		makeHoliday("Ngày Quốc Tế Lao Động", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Ngày Quốc Khánh", parseRuleDate(fmt.Sprint(year, "-09-02")), National, "")}, c.variableHolidays(year))
}
func (c vietnamRules) variableHolidays(year int) []Holiday {

	return concat(c.getHungKingsFestival(year), c.getLunarNewYearHoliday(year), c.getTheExtraDayForIndependenceDay(year))
}
func (c vietnamRules) getHungKingsFestival(year int) []Holiday {

	return []Holiday{makeHoliday("Ngày Giỗ Tổ Hùng Vương", c.chineseToGregorianDate("03-10", year), National, "")}
}
func (c vietnamRules) getLunarNewYearHoliday(year int) []Holiday {
	var firstOfJanInChineseCalendar Date

	firstOfJanInChineseCalendar = c.chineseToGregorianDate("01-01", year)
	return []Holiday{makeHoliday("Ngày Hai Mươi Chín Tết", (firstOfJanInChineseCalendar).subDays(2), National, ""),
		makeHoliday("Ngày Ba Mươi Tết", (firstOfJanInChineseCalendar).subDay(), National, ""),
		makeHoliday("Mùng Một Tết Âm Lịch", firstOfJanInChineseCalendar, National, ""),
		makeHoliday("Mùng Hai Tết Âm Lịch", (firstOfJanInChineseCalendar).addDay(), National, ""),
		makeHoliday("Mùng Ba Tết Âm Lịch", (firstOfJanInChineseCalendar).addDays(2), National, ""),
		makeHoliday("Mùng Bốn Tết Âm Lịch", (firstOfJanInChineseCalendar).addDays(3), National, ""),
		makeHoliday("Mùng Năm Tết Âm Lịch", (firstOfJanInChineseCalendar).addDays(4), National, "")}
}
func (c vietnamRules) getTheExtraDayForIndependenceDay(year int) []Holiday {
	var independenceDay Date

	if year < 2021 {
		return []Holiday{}
	}
	independenceDay = parseRuleDate(fmt.Sprint(year, "-09-02"))
	if (independenceDay).weekday() == 1 {
		return []Holiday{makeHoliday("Ngày Sau Quốc Khánh", (independenceDay).addDay(), National, "")}
	}
	if (independenceDay).weekday() == 2 {
		return []Holiday{makeHoliday("Ngày Trước Quốc Khánh", (independenceDay).subDay(), National, "")}
	}
	if (independenceDay).weekday() == 3 {
		return []Holiday{makeHoliday("Ngày Trước Quốc Khánh", (independenceDay).subDay(), National, "")}
	}
	if (independenceDay).weekday() == 4 {
		return []Holiday{makeHoliday("Ngày Sau Quốc Khánh", (independenceDay).addDay(), National, "")}
	}
	if (independenceDay).weekday() == 5 {
		return []Holiday{makeHoliday("Ngày Trước Quốc Khánh", (independenceDay).subDay(), National, "")}
	}
	if (independenceDay).weekday() == 6 {
		return []Holiday{makeHoliday("Ngày Trước Quốc Khánh", (independenceDay).subDay(), National, "")}
	}
	if (independenceDay).weekday() == 0 {
		return []Holiday{makeHoliday("Ngày Sau Quốc Khánh", (independenceDay).addDays(2), National, "")}
	}
	return []Holiday{}
}
