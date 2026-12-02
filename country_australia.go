package holidays

import (
	"fmt"
)

type australiaRules struct{ ruleContext }

func (c australiaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("New Year's Day", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Australia Day", parseRuleDate(fmt.Sprint(year, "-01-26")), National, ""),
		makeHoliday("Anzac Day", parseRuleDate(fmt.Sprint(year, "-04-25")), National, ""),
		makeHoliday("Christmas Day", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Boxing Day", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c australiaRules) variableHolidays(year int) []Holiday {
	var easter Date

	var reconciliationDay Date

	easter = c.easter(year)
	return concat([]Holiday{makeHoliday("Good Friday", (easter).subDays(2), National, ""), makeHoliday("Easter Monday", (easter).addDay(), National, "")}, func() []Holiday {
		switch c.region {
		case "act":
			return concat([]Holiday{makeHoliday("Canberra Day", parseRuleDate(fmt.Sprint("second monday of march ", year)), National, ""), makeHoliday("Easter Saturday", (easter).subDay(), National, ""), makeHoliday("Easter Sunday", easter, National, "")}, func() []Holiday {
				if !(func() Date { reconciliationDay = (ruleDate(year, 5, 27)).modify("monday"); return reconciliationDay }()).IsZero() {
					return []Holiday{makeHoliday("Reconciliation Day", reconciliationDay, National, "")}
				}
				return []Holiday{}
			}(), []Holiday{makeHoliday(c.sovereignBirthdayKey(year), parseRuleDate(fmt.Sprint("second monday of june ", year)), National, ""), makeHoliday("Labour Day", parseRuleDate(fmt.Sprint("first monday of october ", year)), National, "")})
		case "nsw":
			return []Holiday{makeHoliday("Easter Saturday", (easter).subDay(), National, ""),
				makeHoliday("Easter Sunday", easter, National, ""),
				makeHoliday(c.sovereignBirthdayKey(year), parseRuleDate(fmt.Sprint("second monday of june ", year)), National, ""),
				makeHoliday("Labour Day", parseRuleDate(fmt.Sprint("first monday of october ", year)), National, "")}
		case "nt":
			return []Holiday{makeHoliday("Easter Saturday", (easter).subDay(), National, ""),
				makeHoliday("May Day", parseRuleDate(fmt.Sprint("first monday of may ", year)), National, ""),
				makeHoliday("Picnic Day", parseRuleDate(fmt.Sprint("first monday of august ", year)), National, "")}
		case "qld":
			return []Holiday{makeHoliday("The day after Good Friday", (easter).subDay(), National, ""),
				makeHoliday("Easter Sunday", easter, National, ""),
				makeHoliday("Labour Day", parseRuleDate(fmt.Sprint("first monday of may ", year)), National, ""),
				makeHoliday(c.sovereignBirthdayKey(year), parseRuleDate(fmt.Sprint("first monday of october ", year)), National, "")}
		case "sa":
			return []Holiday{makeHoliday("Adelaide Cup Day", func() Date {
				if year < 2006 {
					return parseRuleDate(fmt.Sprint("third monday of may ", year))
				}
				return parseRuleDate(fmt.Sprint("second monday of march ", year))
			}(), National, ""),
				makeHoliday("The day after Good Friday", (easter).subDay(), National, ""),
				makeHoliday(c.sovereignBirthdayKey(year), parseRuleDate(fmt.Sprint("second monday of june ", year)), National, ""),
				makeHoliday("Labour Day", parseRuleDate(fmt.Sprint("first monday of october ", year)), National, "")}
		case "tas":
			return []Holiday{makeHoliday("Eight Hours Day", parseRuleDate(fmt.Sprint("second monday of march ", year)), National, ""),
				makeHoliday(c.sovereignBirthdayKey(year), parseRuleDate(fmt.Sprint("second monday of june ", year)), National, "")}
		case "vic":
			return concat([]Holiday{makeHoliday("Labour Day", parseRuleDate(fmt.Sprint("second monday of march ", year)), National, ""), makeHoliday("Saturday before Easter Sunday", (easter).subDay(), National, ""), makeHoliday("Easter Sunday", easter, National, ""), makeHoliday(c.sovereignBirthdayKey(year), parseRuleDate(fmt.Sprint("second monday of june ", year)), National, "")}, func() []Holiday {
				if !(c.fridayBeforeAflGrandFinal(year)).IsZero() {
					return []Holiday{makeHoliday("Friday before AFL Grand Final", c.fridayBeforeAflGrandFinal(year), National, "")}
				}
				return []Holiday{}
			}(), []Holiday{makeHoliday("Melbourne Cup", parseRuleDate(fmt.Sprint("first tuesday of november ", year)), National, "")})
		case "wa":
			return []Holiday{makeHoliday("Labour Day", parseRuleDate(fmt.Sprint("first monday of march ", year)), National, ""),
				makeHoliday("Easter Sunday", easter, National, ""),
				makeHoliday("Western Australia Day", parseRuleDate(fmt.Sprint("first monday of june ", year)), National, ""),
				makeHoliday(c.sovereignBirthdayKey(year), parseRuleDate(fmt.Sprint("last monday of september ", year)), National, "")}
		default:
			return []Holiday{}
		}
	}())
}
func (c australiaRules) fridayBeforeAflGrandFinal(year int) Date {

	if year < 2015 {
		return Date{}
	}
	return func() Date {
		switch year {
		case 2015:
			return parseRuleDate("2015-10-02")
		case 2020:
			return parseRuleDate("2020-10-23")
		case 2022:
			return parseRuleDate("2022-09-23")
		default:
			return parseRuleDate(fmt.Sprint("last friday of september ", year))
		}
	}()
}
func (c australiaRules) sovereignBirthdayKey(year int) string {
	var changeYear int

	changeYear = func() int {
		if c.region == "wa" {
			return 2022
		}
		return 2023
	}()
	return func() string {
		if year >= changeYear {
			return "King's Birthday"
		}
		return "Queen's Birthday"
	}()
}
