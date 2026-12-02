package holidays

import (
	"fmt"
)

type indonesiaRules struct{ ruleContext }

func (c indonesiaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Tahun Baru", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Hari Buruh Internasional", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Hari Lahir Pancasila", parseRuleDate(fmt.Sprint(year, "-06-01")), National, ""),
		makeHoliday("Hari Kemerdekaan", parseRuleDate(fmt.Sprint(year, "-08-17")), National, ""),
		makeHoliday("Hari Raya Natal", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c indonesiaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Tahun Baru Imlek", c.chineseToGregorianDate("01-01", year), National, ""),
		makeHoliday("Jumat Agung", (easter).subDays(2), National, ""),
		makeHoliday("Hari Paskah", easter, National, ""),
		makeHoliday("Kenaikan Yesus Kristus", (easter).addDays(39), National, "")}
}
