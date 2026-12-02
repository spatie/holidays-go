package holidays

import (
	"fmt"
)

type walesRules struct{ ruleContext }

func (c walesRules) allHolidays(year int) []Holiday {

	return concat(c.observedHolidays(year), c.earlyMayBankHoliday(year), c.variableHolidays(year), c.oneOffHolidays(year))
}
func (c walesRules) observedHolidays(year int) []Holiday {
	var holidays map[string]Date

	var result []Holiday

	var observedDay Date

	holidays = map[string]Date{"New Year's Day": ruleDate(year, 1, 1),
		"Christmas Day": ruleDate(year, 12, 25),
		"Boxing Day":    ruleDate(year, 12, 26)}
	result = []Holiday{}
	for name, date := range holidays {
		observedDay = func() Date {
			switch name {
			case "Christmas Day":
				return c.observedChristmasDay(date)
			case "Boxing Day":
				return c.observedBoxingDay(date)
			default:
				return c.weekendToNextMonday(date)
			}
		}()
		if !(observedDay).IsZero() {
			result = append(result, makeHoliday(fmt.Sprint(name, " (substitute day)"), observedDay, National, ""))
		} else {
			result = append(result, makeHoliday(name, date, National, ""))
		}
	}
	return result
}
func (c walesRules) variableHolidays(year int) []Holiday {
	var easterSunday Date

	var goodFriday Date

	var easterMonday Date

	easterSunday = c.easter(year)
	goodFriday = (easterSunday).subDays(2)
	easterMonday = (easterSunday).addDay()
	return []Holiday{makeHoliday("Good Friday", goodFriday, National, ""),
		makeHoliday("Easter Monday", easterMonday, National, ""),
		makeHoliday("Spring bank holiday", parseRuleDate(fmt.Sprint("last monday of may ", year)), National, ""),
		makeHoliday("Summer bank holiday", parseRuleDate(fmt.Sprint("last monday of august ", year)), National, "")}
}
func (c walesRules) earlyMayBankHoliday(year int) []Holiday {

	if year == 2020 {
		return []Holiday{makeHoliday("Early May bank holiday (VE day)", parseRuleDate("2020-05-08"), National, "")}
	}
	return []Holiday{makeHoliday("Early May bank holiday", parseRuleDate(fmt.Sprint("first monday of may ", year)), National, "")}
}
func (c walesRules) oneOffHolidays(year int) []Holiday {

	return func() []Holiday {
		switch year {
		case 2022:
			return []Holiday{makeHoliday("Platinum Jubilee bank holiday", parseRuleDate("2022-06-03"), National, ""),
				makeHoliday("Bank Holiday for the State Funeral of Queen Elizabeth II", parseRuleDate("2022-09-19"), National, "")}
		case 2023:
			return []Holiday{makeHoliday("Bank holiday for the coronation of King Charles III", parseRuleDate("2023-05-08"), National, "")}
		default:
			return []Holiday{}
		}
	}()
}
