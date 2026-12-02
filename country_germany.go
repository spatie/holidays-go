package holidays

import (
	"fmt"
)

type germanyRules struct{ ruleContext }

func (c germanyRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Neujahr", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Tag der Arbeit", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("1. Weihnachtstag", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("2. Weihnachtstag", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year), c.historicalHolidays(year), c.regionHolidays(year))
}
func (c germanyRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Karfreitag", (easter).subDays(2), National, ""),
		makeHoliday("Ostermontag", (easter).addDay(), National, ""),
		makeHoliday("Himmelfahrt", (easter).addDays(39), National, ""),
		makeHoliday("Pfingstmontag", (easter).addDays(50), National, "")}
}
func (c germanyRules) historicalHolidays(year int) []Holiday {
	var holidays []Holiday

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("Tag der deutschen Einheit", func() Date {
		if (year >= 1954) && (year <= 1990) {
			return parseRuleDate(fmt.Sprint(year, "-06-17"))
		}
		return parseRuleDate(fmt.Sprint(year, "-10-03"))
	}(), National, ""))
	if (year >= 1990) && (year <= 1994) {
		holidays = append(holidays, makeHoliday("Buß- und Bettag", c.getRepentanceAndPrayerDay(year), National, ""))
	}
	if year == 2017 {
		holidays = append(holidays, makeHoliday("Reformationstag", parseRuleDate(fmt.Sprint(year, "-10-31")), National, ""))
	}
	return holidays
}
func (c germanyRules) regionHolidays(year int) []Holiday {
	var easter Date

	var byHolidays []Holiday

	var beHolidays []Holiday

	var mvHolidays []Holiday

	var snHolidays []Holiday

	var stHolidays []Holiday

	var thHolidays []Holiday

	easter = c.easter(year)
	switch c.region {
	case "DE-BW":
		return []Holiday{makeHoliday("Heilige Drei Könige", parseRuleDate(fmt.Sprint(year, "-01-06")), Regional, "DE-BW"),
			makeHoliday("Fronleichnam", (easter).addDays(60), Regional, "DE-BW"),
			makeHoliday("Allerheiligen", parseRuleDate(fmt.Sprint(year, "-11-01")), Regional, "DE-BW")}
	case "DE-BY":
		byHolidays = []Holiday{makeHoliday("Heilige Drei Könige", parseRuleDate(fmt.Sprint(year, "-01-06")), Regional, "DE-BY"),
			makeHoliday("Fronleichnam", (easter).addDays(60), Regional, "DE-BY"),
			makeHoliday("Allerheiligen", parseRuleDate(fmt.Sprint(year, "-11-01")), Regional, "DE-BY"),
			makeHoliday("Mariä Himmelfahrt", parseRuleDate(fmt.Sprint(year, "-08-15")), Regional, "DE-BY")}
		if (year >= 1948) && (year <= 1969) {
			byHolidays = append(byHolidays, makeHoliday("Josefstag", parseRuleDate(fmt.Sprint(year, "-03-19")), Regional, "DE-BY"))
		}
		return byHolidays
	case "DE-BE":
		beHolidays = []Holiday{}
		if year >= 2019 {
			beHolidays = append(beHolidays, makeHoliday("Internationaler Frauentag", parseRuleDate(fmt.Sprint(year, "-03-08")), Regional, "DE-BE"))
		}
		if (year == 2020) || (year == 2025) {
			beHolidays = append(beHolidays, makeHoliday("Tag der Befreiung", parseRuleDate(fmt.Sprint(year, "-05-08")), Regional, "DE-BE"))
		}
		if year == 2028 {
			beHolidays = append(beHolidays, makeHoliday("75-jähriges Jubiläum des Volksaufstands in der DDR", parseRuleDate(fmt.Sprint(year, "-06-17")), Regional, "DE-BE"))
		}
		return beHolidays
	case "DE-BB":
		if year >= 1991 {
			return []Holiday{makeHoliday("Ostersonntag", easter, Regional, "DE-BB"),
				makeHoliday("Reformationstag", parseRuleDate(fmt.Sprint(year, "-10-31")), Regional, "DE-BB"),
				makeHoliday("Pfingstsonntag", (easter).addDays(49), Regional, "DE-BB")}
		}
		return []Holiday{makeHoliday("Ostersonntag", easter, Regional, "DE-BB"),
			makeHoliday("Pfingstsonntag", (easter).addDays(49), Regional, "DE-BB")}
	case "DE-HB", "DE-HH", "DE-NI", "DE-SH":
		if year >= 2017 {
			return []Holiday{makeHoliday("Reformationstag", parseRuleDate(fmt.Sprint(year, "-10-31")), Regional, c.region)}
		}
		return []Holiday{}
	case "DE-HE":
		return []Holiday{makeHoliday("Ostersonntag", easter, Regional, "DE-HE"),
			makeHoliday("Pfingstsonntag", (easter).addDays(49), Regional, "DE-HE"),
			makeHoliday("Fronleichnam", (easter).addDays(60), Regional, "DE-HE")}
	case "DE-MV":
		mvHolidays = []Holiday{}
		if year >= 1990 {
			mvHolidays = append(mvHolidays, makeHoliday("Reformationstag", parseRuleDate(fmt.Sprint(year, "-10-31")), Regional, "DE-MV"))
		}
		if year >= 2023 {
			mvHolidays = append(mvHolidays, makeHoliday("Internationaler Frauentag", parseRuleDate(fmt.Sprint(year, "-03-08")), Regional, "DE-MV"))
		}
		return mvHolidays
	case "DE-NW", "DE-RP":
		return []Holiday{makeHoliday("Fronleichnam", (easter).addDays(60), Regional, c.region),
			makeHoliday("Allerheiligen", parseRuleDate(fmt.Sprint(year, "-11-01")), Regional, c.region)}
	case "DE-SL":
		return []Holiday{makeHoliday("Fronleichnam", (easter).addDays(60), Regional, "DE-SL"),
			makeHoliday("Allerheiligen", parseRuleDate(fmt.Sprint(year, "-11-01")), Regional, "DE-SL"),
			makeHoliday("Mariä Himmelfahrt", parseRuleDate(fmt.Sprint(year, "-08-15")), Regional, "DE-SL")}
	case "DE-SN":
		snHolidays = []Holiday{}
		if year >= 1990 {
			snHolidays = append(snHolidays, makeHoliday("Reformationstag", parseRuleDate(fmt.Sprint(year, "-10-31")), Regional, "DE-SN"))
		}
		if year > 1994 {
			snHolidays = append(snHolidays, makeHoliday("Buß- und Bettag", c.getRepentanceAndPrayerDay(year), Regional, "DE-SN"))
		}
		return snHolidays
	case "DE-ST":
		stHolidays = []Holiday{}
		if year >= 1990 {
			stHolidays = append(stHolidays, makeHoliday("Reformationstag", parseRuleDate(fmt.Sprint(year, "-10-31")), Regional, "DE-ST"))
		}
		if year >= 1991 {
			stHolidays = append(stHolidays, makeHoliday("Heilige Drei Könige", parseRuleDate(fmt.Sprint(year, "-01-06")), Regional, "DE-ST"))
		}
		return stHolidays
	case "DE-TH":
		thHolidays = []Holiday{}
		if year >= 1990 {
			thHolidays = append(thHolidays, makeHoliday("Reformationstag", parseRuleDate(fmt.Sprint(year, "-10-31")), Regional, "DE-TH"))
		}
		if year >= 2019 {
			thHolidays = append(thHolidays, makeHoliday("Weltkindertag", parseRuleDate(fmt.Sprint(year, "-09-20")), Regional, "DE-TH"))
		}
		return thHolidays
	}
	return []Holiday{}
}
func (c germanyRules) getRepentanceAndPrayerDay(year int) Date {

	return parseRuleDate(fmt.Sprint("next wednesday ", year, "-11-15"))
}
