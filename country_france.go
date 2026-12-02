package holidays

import (
	"fmt"
)

type franceRules struct{ ruleContext }

func (c franceRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Jour de l'An", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Fête du Travail", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Victoire 1945", parseRuleDate(fmt.Sprint(year, "-05-08")), National, ""),
		makeHoliday("Fête Nationale", parseRuleDate(fmt.Sprint(year, "-07-14")), National, ""),
		makeHoliday("Assomption", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Toussaint", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Armistice 1918", parseRuleDate(fmt.Sprint(year, "-11-11")), National, ""),
		makeHoliday("Noël", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year), c.regionHolidays(year))
}
func (c franceRules) variableHolidays(year int) []Holiday {
	var easter Date

	var holidays []Holiday

	easter = c.easter(year)
	holidays = []Holiday{makeHoliday("Lundi de Pâques", (easter).addDay(), National, ""),
		makeHoliday("Ascension", (easter).addDays(39), National, ""),
		makeHoliday("Lundi de Pentecôte", (easter).addDays(50), National, "")}
	if contains([]string{"FR-57",
		"FR-67",
		"FR-68"}, c.region) {
		holidays = append(holidays, makeHoliday("Vendredi Saint", (easter).subDays(2), National, ""))
	}
	return holidays
}
func (c franceRules) regionHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "FR-57", "FR-67", "FR-68":
			return []Holiday{makeHoliday("Saint-Étienne", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}
		case "FR-971", "FR-MF":
			return []Holiday{makeHoliday("Abolition de l'esclavage", parseRuleDate(fmt.Sprint(year, "-05-27")), National, "")}
		case "FR-972":
			return []Holiday{makeHoliday("Abolition de l'esclavage", parseRuleDate(fmt.Sprint(year, "-05-22")), National, "")}
		case "FR-973":
			return []Holiday{makeHoliday("Abolition de l'esclavage", parseRuleDate(fmt.Sprint(year, "-06-10")), National, "")}
		case "FR-974":
			return []Holiday{makeHoliday("Abolition de l'esclavage", parseRuleDate(fmt.Sprint(year, "-12-20")), National, "")}
		case "FR-976":
			return []Holiday{makeHoliday("Abolition de l'esclavage", parseRuleDate(fmt.Sprint(year, "-04-27")), National, "")}
		case "FR-BL":
			return []Holiday{makeHoliday("Abolition de l'esclavage", parseRuleDate(fmt.Sprint(year, "-10-09")), National, "")}
		default:
			return []Holiday{}
		}
	}()
}
