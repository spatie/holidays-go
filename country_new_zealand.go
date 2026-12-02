package holidays

import (
	"fmt"
)

type newZealandRules struct{ ruleContext }

func (c newZealandRules) allHolidays(year int) []Holiday {

	return concat(c.observedHolidays(year), c.variableHolidays(year))
}
func (c newZealandRules) observedHolidays(year int) []Holiday {
	var holidays map[string]Date

	var result []Holiday

	var observedDay Date

	holidays = map[string]Date{"New Year's Day": ruleDate(year, 1, 1),
		"Day after New Year's Day": ruleDate(year, 1, 2),
		"Waitangi Day":             ruleDate(year, 2, 6),
		"ANZAC Day":                ruleDate(year, 4, 25),
		"Christmas Day":            ruleDate(year, 12, 25),
		"Boxing Day":               ruleDate(year, 12, 26)}
	result = []Holiday{}
	for name, date := range holidays {
		observedDay = func() Date {
			switch name {
			case "Day after New Year's Day":
				return c.secondOfJanuary(year)
			case "Christmas Day":
				return c.observedChristmasDay(date)
			case "Boxing Day":
				return c.observedBoxingDay(date)
			default:
				return c.weekendToNextMonday(date)
			}
		}()
		if !(observedDay).IsZero() {
			result = append(result, makeHoliday(fmt.Sprint(name, " (Mondayisation)"), observedDay, National, ""))
		} else {
			result = append(result, makeHoliday(name, date, National, ""))
		}
	}
	return result
}
func (c newZealandRules) variableHolidays(year int) []Holiday {
	var easterSunday Date

	var goodFriday Date

	var easterMonday Date

	var sovereignTitle string

	var sovereignMonday Date

	var labourMonday Date

	var holidays []Holiday

	var matariki Date

	easterSunday = c.easter(year)
	goodFriday = (easterSunday).subDays(2)
	easterMonday = (easterSunday).addDay()
	sovereignTitle = c.sovereignBirthdayKey(year)
	sovereignMonday = parseRuleDate(fmt.Sprint("first monday of june ", year))
	labourMonday = parseRuleDate(fmt.Sprint("fourth monday of october ", year))
	holidays = []Holiday{makeHoliday("Good Friday", goodFriday, National, ""),
		makeHoliday("Easter Monday", easterMonday, National, ""),
		makeHoliday(sovereignTitle, sovereignMonday, National, ""),
		makeHoliday("Labour Day", labourMonday, National, "")}
	matariki = c.calculateMatariki(year)
	if !(matariki).IsZero() {
		holidays = append(holidays, makeHoliday("Matariki", matariki, National, ""))
	}
	return holidays
}
func (c newZealandRules) secondOfJanuary(year int) Date {
	var newYearsDay Date

	var secondOfJanuary Date

	newYearsDay = parseRuleDate(fmt.Sprint(year, "-01-01"))
	secondOfJanuary = (newYearsDay).addDay()
	return func() Date {
		switch (newYearsDay).dayName() {
		case "Friday":
			return (secondOfJanuary).next("monday")
		case "Saturday", "Sunday":
			return (secondOfJanuary).next("tuesday")
		default:
			return Date{}
		}
	}()
}
func (c newZealandRules) sovereignBirthdayKey(year int) string {

	return func() string {
		if year >= 2023 {
			return "King's Birthday"
		}
		return "Queen's Birthday"
	}()
}
func (c newZealandRules) calculateMatariki(year int) Date {
	var matarikiDates map[int]string

	matarikiDates = map[int]string{2022: "2022-06-24",
		2023: "2023-07-14",
		2024: "2024-06-28",
		2025: "2025-06-20",
		2026: "2026-07-10",
		2027: "2027-06-25",
		2028: "2028-07-14",
		2029: "2029-07-06",
		2030: "2030-06-21",
		2031: "2031-07-11",
		2032: "2032-07-02",
		2033: "2033-06-24",
		2034: "2034-07-07",
		2035: "2035-06-29",
		2036: "2036-07-18",
		2037: "2037-07-10",
		2038: "2038-06-25",
		2039: "2039-07-15",
		2040: "2040-07-06",
		2041: "2041-07-19",
		2042: "2042-07-11",
		2043: "2043-07-03",
		2044: "2044-06-24",
		2045: "2045-07-07",
		2046: "2046-06-29",
		2047: "2047-07-19",
		2048: "2048-07-03",
		2049: "2049-06-25",
		2050: "2050-07-15",
		2051: "2051-06-30",
		2052: "2052-06-21"}
	return func() Date {
		if func() bool { _, ok := matarikiDates[year]; return ok }() {
			return parseRuleDate(matarikiDates[year])
		}
		return Date{}
	}()
}
