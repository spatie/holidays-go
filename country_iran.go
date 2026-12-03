package holidays

import (
	"fmt"
)

type iranRules struct{ ruleContext }

func (c iranRules) allHolidays(year int) []Holiday {

	return []Holiday{makeHoliday("پیروزی انقلاب اسلامی پنجاه و هفت", parseRuleDate(fmt.Sprint(year, "-02-11")), National, ""),
		makeHoliday("روز ملی شدن صنعت نفت", parseRuleDate(fmt.Sprint(year, "-03-19")), National, ""),
		makeHoliday("نخستین روز نوروز", parseRuleDate(fmt.Sprint(year, "-03-20")), National, ""),
		makeHoliday("دومین روز نوروز", parseRuleDate(fmt.Sprint(year, "-03-21")), National, ""),
		makeHoliday("سومین روز نوروز", parseRuleDate(fmt.Sprint(year, "-03-22")), National, ""),
		makeHoliday("چهارمین روز نوروز", parseRuleDate(fmt.Sprint(year, "-03-23")), National, ""),
		makeHoliday("روز جمهوری اسلامی", parseRuleDate(fmt.Sprint(year, "-03-31")), National, ""),
		makeHoliday("سیزده بدر", parseRuleDate(fmt.Sprint(year, "-04-01")), National, ""),
		makeHoliday("رحلت روح\u200cالله خمینی", parseRuleDate(fmt.Sprint(year, "-06-03")), National, ""),
		makeHoliday("قیام ۱۵ خرداد", parseRuleDate(fmt.Sprint(year, "-06-04")), National, "")}
}
