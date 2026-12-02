package holidays

import (
	"fmt"
)

type georgiaRules struct{ ruleContext }

func (c georgiaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("ახალი წელი", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("ახალი წლის სადღესასწაულო დღე", parseRuleDate(fmt.Sprint(year, "-01-02")), National, ""),
		makeHoliday("შობა", parseRuleDate(fmt.Sprint(year, "-01-07")), National, ""),
		makeHoliday("ნათლისღება", parseRuleDate(fmt.Sprint(year, "-01-19")), National, ""),
		makeHoliday("დედის დღე", parseRuleDate(fmt.Sprint(year, "-03-03")), National, ""),
		makeHoliday("ქალთა საერთაშორისო დღე", parseRuleDate(fmt.Sprint(year, "-03-08")), National, ""),
		makeHoliday("ერთიანობის დღე", parseRuleDate(fmt.Sprint(year, "-04-09")), National, ""),
		makeHoliday("გამარჯვების დღე", parseRuleDate(fmt.Sprint(year, "-05-09")), National, ""),
		makeHoliday("წმ. ანდრია პირველწოდებულის ხსენების დღე", parseRuleDate(fmt.Sprint(year, "-05-12")), National, ""),
		makeHoliday("ოჯახის სიწმინდის დღე", parseRuleDate(fmt.Sprint(year, "-05-17")), National, ""),
		makeHoliday("დამოუკიდებლობის დღე", parseRuleDate(fmt.Sprint(year, "-05-26")), National, ""),
		makeHoliday("მარიამობა", parseRuleDate(fmt.Sprint(year, "-08-28")), National, ""),
		makeHoliday("სვეტიცხოვლობა", parseRuleDate(fmt.Sprint(year, "-10-14")), National, ""),
		makeHoliday("გიორგობა", parseRuleDate(fmt.Sprint(year, "-11-23")), National, "")}, c.variableHolidays(year))
}
func (c georgiaRules) variableHolidays(year int) []Holiday {
	var orthodoxEaster Date

	orthodoxEaster = c.orthodoxEaster(year)
	return []Holiday{makeHoliday("აღდგომა", orthodoxEaster, National, ""),
		makeHoliday("წითელი პარასკევი", (orthodoxEaster).subDays(2), National, ""),
		makeHoliday("დიდი შაბათი", (orthodoxEaster).subDay(), National, ""),
		makeHoliday("მიცვალებულთა მოხსენიების დღე", (orthodoxEaster).addDay(), National, "")}
}
