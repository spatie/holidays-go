package holidays

import (
	"fmt"
)

type northernIrelandRules struct{ ruleContext }

func (c northernIrelandRules) allHolidays(year int) []Holiday {

	return concat(c.observedHolidays(year), c.earlyMayBankHoliday(year), c.variableHolidays(year), c.oneOffHolidays(year))
}
func (c northernIrelandRules) observedHolidays(year int) []Holiday {
	var holidays map[string]Date

	var result []Holiday

	var observedDay Date

	holidays = map[string]Date{"New Year's Day": ruleDate(year, 1, 1),
		"St Patrick's Day":                      ruleDate(year, 3, 17),
		"Battle of the Boyne (Orangemen's Day)": ruleDate(year, 7, 12),
		"Christmas Day":                         ruleDate(year, 12, 25),
		"Boxing Day":                            ruleDate(year, 12, 26)}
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
func (c northernIrelandRules) variableHolidays(year int) []Holiday {
	return (walesRules{c.ruleContext}).variableHolidays(year)
}
func (c northernIrelandRules) earlyMayBankHoliday(year int) []Holiday {
	return (walesRules{c.ruleContext}).earlyMayBankHoliday(year)
}
func (c northernIrelandRules) oneOffHolidays(year int) []Holiday {
	return (walesRules{c.ruleContext}).oneOffHolidays(year)
}
