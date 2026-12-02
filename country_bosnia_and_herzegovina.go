package holidays

import (
	"fmt"
)

type bosniaAndHerzegovinaRules struct{ ruleContext }

var bosniaAndHerzegovinaREGIONS = []string{"ba-rs",
	"ba-fbih",
	"ba-bd"}

func (c bosniaAndHerzegovinaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Nova godina - prvi dan", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Nova godina - drugi dan", parseRuleDate(fmt.Sprint(year, "-01-02")), National, ""),
		makeHoliday("Badnji dan (za pravoslavce)", parseRuleDate(fmt.Sprint(year, "-01-06")), National, ""),
		makeHoliday("Božić (za pravoslavce)", parseRuleDate(fmt.Sprint(year, "-01-07")), National, ""),
		makeHoliday("Praznik rada - prvi dan", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Praznik rada - drugi dan", parseRuleDate(fmt.Sprint(year, "-05-02")), National, ""),
		makeHoliday("Badnji dan (za rimokatolike)", parseRuleDate(fmt.Sprint(year, "-12-24")), National, ""),
		makeHoliday("Božić (za rimokatolike)", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.regionHolidays(year))
}
func (c bosniaAndHerzegovinaRules) regionHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "ba-rs":
			return []Holiday{makeHoliday("Dan Republike", parseRuleDate(fmt.Sprint(year, "-01-09")), National, ""),
				makeHoliday("Dan pobjede nad fašizmom", parseRuleDate(fmt.Sprint(year, "-05-09")), National, ""),
				makeHoliday("Dan uspostavljanja Opšteg okvirnog sporazuma za mir u BiH", parseRuleDate(fmt.Sprint(year, "-11-21")), National, "")}
		case "ba-fbih":
			return []Holiday{makeHoliday("Dan nezavisnosti Bosne i Hercegovine", parseRuleDate(fmt.Sprint(year, "-03-01")), National, ""),
				makeHoliday("Dan državnosti Bosne i Hercegovine", parseRuleDate(fmt.Sprint(year, "-11-25")), National, "")}
		case "ba-bd":
			return []Holiday{makeHoliday("Dan uspostavljanja Brčko distrikta", parseRuleDate(fmt.Sprint(year, "-03-08")), National, "")}
		default:
			return []Holiday{}
		}
	}()
}
func (c bosniaAndHerzegovinaRules) variableHolidays(year int) []Holiday {
	var orthodoxEaster Date

	var orthodoxGoodFriday Date

	var orthodoxEasterMonday Date

	var easter Date

	var goodFriday Date

	var easterMonday Date

	orthodoxEaster = c.orthodoxEaster(year)
	orthodoxGoodFriday = (orthodoxEaster).subDays(2)
	orthodoxEasterMonday = (orthodoxEaster).addDay()
	easter = c.easter(year)
	goodFriday = (easter).subDays(2)
	easterMonday = (easter).addDay()
	return []Holiday{makeHoliday("Vaskrs (za pravoslavce)", orthodoxEaster, National, ""),
		makeHoliday("Vaskršnji ponedjeljak (za pravoslavce)", orthodoxEasterMonday, National, ""),
		makeHoliday("Veliki petak (za pravoslavce)", orthodoxGoodFriday, National, ""),
		makeHoliday("Vaskrs (za rimokatolike)", easter, National, ""),
		makeHoliday("Vaskršnji ponedjeljak (za rimokatolike)", easterMonday, National, ""),
		makeHoliday("Veliki petak (za rimokatolike)", goodFriday, National, "")}
}
