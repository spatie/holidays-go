package holidays

import (
	"fmt"
)

type albaniaRules struct{ ruleContext }

func (c albaniaRules) eidAlFitrDates() dateTable {

	return dateTable{2024: []string{"04-10"},
		2025: []string{"03-30"},
		2026: []string{"03-20"},
		2027: []string{"03-09"},
		2028: []string{"02-26"},
		2029: []string{"02-14"},
		2030: []string{"02-04"},
		2031: []string{"01-24"},
		2032: []string{"01-14"},
		2033: []string{"01-02"},
		2034: []string{"12-12"}}
}
func (c albaniaRules) eidAlAdhaDates() dateTable {

	return dateTable{2024: []string{"06-17"},
		2025: []string{"06-07"},
		2026: []string{"05-27"},
		2027: []string{"05-17"},
		2028: []string{"05-05"},
		2029: []string{"04-24"},
		2030: []string{"04-14"},
		2031: []string{"04-03"},
		2032: []string{"03-22"},
		2033: []string{"03-12"},
		2034: []string{"03-01"}}
}
func (c albaniaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Viti i Ri", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Dita e Verës", parseRuleDate(fmt.Sprint(year, "-03-14")), National, ""),
		makeHoliday("Dita e Sulltan Nevruzit", parseRuleDate(fmt.Sprint(year, "-03-22")), National, ""),
		makeHoliday("Dita Ndërkombëtare e Punëtorëve", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Dita e Shenjtërimit të Shenjt Terezës", parseRuleDate(fmt.Sprint(year, "-09-05")), National, ""),
		makeHoliday("Dita e Pavarësisë", parseRuleDate(fmt.Sprint(year, "-11-28")), National, ""),
		makeHoliday("Dita e Çlirimit", parseRuleDate(fmt.Sprint(year, "-11-29")), National, ""),
		makeHoliday("Dita Kombëtare e Rinisë", parseRuleDate(fmt.Sprint(year, "-12-08")), National, ""),
		makeHoliday("Krishtlindja", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year), c.islamicHolidays(year))
}
func (c albaniaRules) variableHolidays(year int) []Holiday {

	return []Holiday{makeHoliday("E diela e Pashkëve Katolike", c.easter(year), National, ""),
		makeHoliday("E diela e Pashkëve Ortodokse", c.orthodoxEaster(year), National, "")}
}
func (c albaniaRules) islamicHolidays(year int) []Holiday {
	var dates dateTable

	var eidAlFitrDate string

	var eidAlAdhaDate string

	if (year < 2024) || (year > 2034) {
		panic(ruleFailure{ErrUnsupportedYear})
	}
	dates = c.eidAlFitrDates()
	eidAlFitrDate = optionalTableValue(dates, year)
	dates = c.eidAlAdhaDates()
	eidAlAdhaDate = optionalTableValue(dates, year)
	return []Holiday{makeHoliday("Dita e Bajramit të Madh", parseRuleDate(fmt.Sprint(year, "-", eidAlFitrDate)), Religious, ""),
		makeHoliday("Dita e Kurban Bajramit", parseRuleDate(fmt.Sprint(year, "-", eidAlAdhaDate)), Religious, "")}
}
