package holidays

import (
	"fmt"
)

type switzerlandRules struct{ ruleContext }

var switzerlandREGIONS = []string{"ch-ag",
	"ch-ar",
	"ch-ai",
	"ch-bl",
	"ch-bs",
	"ch-be",
	"ch-fr",
	"ch-fr-c",
	"ch-fr-r",
	"ch-ge",
	"ch-gl",
	"ch-gr",
	"ch-ju",
	"ch-lu",
	"ch-ne",
	"ch-nw",
	"ch-ow",
	"ch-sh",
	"ch-sz",
	"ch-so",
	"ch-sg",
	"ch-ti",
	"ch-tg",
	"ch-ur",
	"ch-vd",
	"ch-vs",
	"ch-zg",
	"ch-zh"}
var switzerlandNEW_YEARS_DAY = "Neujahr"
var switzerlandNEW_YEARS_NEXT_DAY = "Neujahrs nächster tag"
var switzerlandBERCHTOLDS_DAY = "Berchtoldstag"
var switzerlandTHREE_KINGS_DAY = "Heilige Drei Könige"
var switzerlandNEUCHATEL_REPUBLIC_DAY = "Neuenburger Republik tag"
var switzerlandSAINT_JOSEPHS_DAY = "Josefstag"
var switzerlandGOOD_FRIDAY = "Karfreitag"
var switzerlandEASTER_MONDAY = "Ostermontag"
var switzerlandLABOUR_DAY = "Tag der Arbeit"
var switzerlandASCENSION_DAY = "Auffahrt"
var switzerlandWHIT_MONDAY = "Pfingstmontag"
var switzerlandCORPUS_CHRISTI = "Fronleichnam"
var switzerlandSWISS_NATIONAL_HOLIDAY = "Bundesfeier"
var switzerlandSWISS_NATIONAL_HOLIDAY_NEXT_DAY = "Bundesfeier nächster tag"
var switzerlandASSUMPTION_DAY = "Maria Himmelfahrt"
var switzerlandGENEVA_DAY_OF_FASTING = "Genfer Fasten"
var switzerlandFEDERAL_DAY_OF_THANKSGIVING_REPENTANCE_AND_PRAYER = "Buss- und Bettag"
var switzerlandFEDERAL_DAY_OF_THANKSGIVING_REPENTANCE_AND_PRAYER_MONDAY = "Buss- und Bettag Montag"
var switzerlandALL_SAINTS_DAY = "Allerheiligen"
var switzerlandIMMACULATE_CONCEPTION = "Maria Empfängnis"
var switzerlandCHRISTMAS_DAY = "Weihnachtstag"
var switzerlandCHRISTMAS_NEXT_DAY = "Weihnachtsnächstertag"
var switzerlandSAINT_STEPHENS_DAY = "Stephanstag"
var switzerlandGENEVA_REPUBLIC_DAY = "Genf Republik tag"

func (c switzerlandRules) regionalHolidays(year int) []Holiday {
	var easter Date

	var sharedHolidays []Holiday

	var regionallyDifferentHolidays map[string]Date

	var currentRegion []string

	var regionalHolidayData map[string]Date

	var regionalHolidays []Holiday

	if c.region == "" {
		return []Holiday{}
	}
	easter = c.easter(year)
	sharedHolidays = []Holiday{makeHoliday(switzerlandNEW_YEARS_DAY, parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday(switzerlandASCENSION_DAY, (easter).addDays(39), National, ""),
		makeHoliday(switzerlandSWISS_NATIONAL_HOLIDAY, parseRuleDate(fmt.Sprint(year, "-08-01")), National, ""),
		makeHoliday(switzerlandCHRISTMAS_DAY, parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}
	regionallyDifferentHolidays = map[string]Date{switzerlandNEW_YEARS_NEXT_DAY: ruleDate(year, 1, 2),
		switzerlandBERCHTOLDS_DAY:                                           ruleDate(year, 1, 2),
		switzerlandTHREE_KINGS_DAY:                                          ruleDate(year, 1, 6),
		switzerlandNEUCHATEL_REPUBLIC_DAY:                                   ruleDate(year, 3, 1),
		switzerlandSAINT_JOSEPHS_DAY:                                        ruleDate(year, 3, 19),
		switzerlandGOOD_FRIDAY:                                              (easter).subDays(2),
		switzerlandEASTER_MONDAY:                                            (easter).addDay(),
		switzerlandLABOUR_DAY:                                               ruleDate(year, 5, 1),
		switzerlandWHIT_MONDAY:                                              (easter).addDays(50),
		switzerlandCORPUS_CHRISTI:                                           (easter).addDays(60),
		switzerlandSWISS_NATIONAL_HOLIDAY_NEXT_DAY:                          ruleDate(year, 8, 2),
		switzerlandASSUMPTION_DAY:                                           ruleDate(year, 8, 15),
		switzerlandGENEVA_DAY_OF_FASTING:                                    (parseRuleDate(fmt.Sprint("first sunday of September ", year))).addDays(4),
		switzerlandFEDERAL_DAY_OF_THANKSGIVING_REPENTANCE_AND_PRAYER:        parseRuleDate(fmt.Sprint("third sunday of September ", year)),
		switzerlandFEDERAL_DAY_OF_THANKSGIVING_REPENTANCE_AND_PRAYER_MONDAY: (parseRuleDate(fmt.Sprint("third sunday of September ", year))).addDay(),
		switzerlandALL_SAINTS_DAY:                                           ruleDate(year, 11, 1),
		switzerlandIMMACULATE_CONCEPTION:                                    ruleDate(year, 12, 8),
		switzerlandSAINT_STEPHENS_DAY:                                       ruleDate(year, 12, 26),
		switzerlandCHRISTMAS_NEXT_DAY:                                       ruleDate(year, 12, 26),
		switzerlandGENEVA_REPUBLIC_DAY:                                      ruleDate(year, 12, 31)}
	currentRegion = func() []string {
		switch c.region {
		case "ch-ag":
			return []string{switzerlandGOOD_FRIDAY}
		case "ch-ar":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandWHIT_MONDAY,
				switzerlandSAINT_STEPHENS_DAY}
		case "ch-ai":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandWHIT_MONDAY,
				switzerlandCORPUS_CHRISTI,
				switzerlandSAINT_STEPHENS_DAY}
		case "ch-bl":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandLABOUR_DAY,
				switzerlandWHIT_MONDAY,
				switzerlandSAINT_STEPHENS_DAY}
		case "ch-bs":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandLABOUR_DAY,
				switzerlandWHIT_MONDAY,
				switzerlandSAINT_STEPHENS_DAY}
		case "ch-be":
			return []string{switzerlandBERCHTOLDS_DAY,
				switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandWHIT_MONDAY,
				switzerlandSAINT_STEPHENS_DAY}
		case "ch-fr", "ch-fr-c":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandCORPUS_CHRISTI,
				switzerlandASSUMPTION_DAY,
				switzerlandALL_SAINTS_DAY,
				switzerlandIMMACULATE_CONCEPTION}
		case "ch-fr-r":
			return []string{switzerlandNEW_YEARS_NEXT_DAY,
				switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandWHIT_MONDAY,
				switzerlandSAINT_STEPHENS_DAY}
		case "ch-ge":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandWHIT_MONDAY,
				switzerlandGENEVA_DAY_OF_FASTING,
				switzerlandGENEVA_REPUBLIC_DAY}
		case "ch-gl":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandALL_SAINTS_DAY,
				switzerlandIMMACULATE_CONCEPTION}
		case "ch-gr":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandWHIT_MONDAY,
				switzerlandSAINT_STEPHENS_DAY}
		case "ch-ju":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandLABOUR_DAY,
				switzerlandWHIT_MONDAY,
				switzerlandCORPUS_CHRISTI}
		case "ch-lu":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandCORPUS_CHRISTI,
				switzerlandASSUMPTION_DAY,
				switzerlandALL_SAINTS_DAY,
				switzerlandSAINT_STEPHENS_DAY}
		case "ch-ne":
			return []string{switzerlandNEUCHATEL_REPUBLIC_DAY,
				switzerlandGOOD_FRIDAY,
				switzerlandLABOUR_DAY}
		case "ch-nw":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandCORPUS_CHRISTI,
				switzerlandASSUMPTION_DAY,
				switzerlandALL_SAINTS_DAY,
				switzerlandIMMACULATE_CONCEPTION}
		case "ch-ow":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandCORPUS_CHRISTI,
				switzerlandASSUMPTION_DAY,
				switzerlandALL_SAINTS_DAY,
				switzerlandIMMACULATE_CONCEPTION}
		case "ch-sh":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandWHIT_MONDAY,
				switzerlandSAINT_STEPHENS_DAY}
		case "ch-sz":
			return []string{switzerlandSAINT_JOSEPHS_DAY,
				switzerlandGOOD_FRIDAY,
				switzerlandCORPUS_CHRISTI,
				switzerlandASSUMPTION_DAY,
				switzerlandALL_SAINTS_DAY}
		case "ch-so":
			return []string{switzerlandGOOD_FRIDAY}
		case "ch-sg":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandWHIT_MONDAY,
				switzerlandALL_SAINTS_DAY,
				switzerlandSAINT_STEPHENS_DAY}
		case "ch-ti":
			return []string{switzerlandTHREE_KINGS_DAY,
				switzerlandEASTER_MONDAY,
				switzerlandASSUMPTION_DAY,
				switzerlandALL_SAINTS_DAY,
				switzerlandSAINT_STEPHENS_DAY}
		case "ch-tg":
			return []string{switzerlandBERCHTOLDS_DAY,
				switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandLABOUR_DAY,
				switzerlandWHIT_MONDAY,
				switzerlandSAINT_STEPHENS_DAY}
		case "ch-ur":
			return []string{switzerlandTHREE_KINGS_DAY,
				switzerlandSAINT_JOSEPHS_DAY,
				switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandWHIT_MONDAY,
				switzerlandCORPUS_CHRISTI,
				switzerlandASSUMPTION_DAY,
				switzerlandALL_SAINTS_DAY,
				switzerlandIMMACULATE_CONCEPTION,
				switzerlandSAINT_STEPHENS_DAY}
		case "ch-vd":
			return []string{switzerlandBERCHTOLDS_DAY,
				switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandWHIT_MONDAY,
				switzerlandFEDERAL_DAY_OF_THANKSGIVING_REPENTANCE_AND_PRAYER_MONDAY}
		case "ch-vs":
			return []string{switzerlandSAINT_JOSEPHS_DAY,
				switzerlandCORPUS_CHRISTI,
				switzerlandASSUMPTION_DAY,
				switzerlandALL_SAINTS_DAY,
				switzerlandIMMACULATE_CONCEPTION}
		case "ch-zg":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandCORPUS_CHRISTI,
				switzerlandASSUMPTION_DAY,
				switzerlandALL_SAINTS_DAY,
				switzerlandIMMACULATE_CONCEPTION}
		case "ch-zh":
			return []string{switzerlandGOOD_FRIDAY,
				switzerlandEASTER_MONDAY,
				switzerlandLABOUR_DAY,
				switzerlandWHIT_MONDAY,
				switzerlandFEDERAL_DAY_OF_THANKSGIVING_REPENTANCE_AND_PRAYER,
				switzerlandSAINT_STEPHENS_DAY}
		default:
			return []string{}
		}
	}()
	regionalHolidayData = filterKeys(regionallyDifferentHolidays, func(key string) bool { return contains(currentRegion, key) })
	regionalHolidays = []Holiday{}
	for name, date := range regionalHolidayData {
		regionalHolidays = append(regionalHolidays, makeHoliday(name, date, Regional, c.region))
	}
	if contains([]string{"ch-ge",
		"ch-ne"}, c.region) && (parseRuleDate(fmt.Sprint(year, "-01-01"))).isSunday() {
		regionalHolidays = append(regionalHolidays, makeHoliday(switzerlandNEW_YEARS_NEXT_DAY, parseRuleDate(fmt.Sprint(year, "-01-02")), Regional, c.region))
	}
	if contains([]string{"ch-ge"}, c.region) && (parseRuleDate(fmt.Sprint(year, "-08-01"))).isSunday() {
		regionalHolidays = append(regionalHolidays, makeHoliday(switzerlandSWISS_NATIONAL_HOLIDAY_NEXT_DAY, parseRuleDate(fmt.Sprint(year, "-08-02")), Regional, c.region))
	}
	if contains([]string{"ch-ge",
		"ch-ne"}, c.region) && (parseRuleDate(fmt.Sprint(year, "-12-25"))).isSunday() {
		regionalHolidays = append(regionalHolidays, makeHoliday(switzerlandCHRISTMAS_NEXT_DAY, parseRuleDate(fmt.Sprint(year, "-12-26")), Regional, c.region))
	}
	return concat(regionalHolidays, sharedHolidays)
}
func (c switzerlandRules) allHolidays(year int) []Holiday {

	if c.region != "" {
		return c.regionalHolidays(year)
	}
	return concat([]Holiday{makeHoliday(switzerlandNEW_YEARS_DAY, parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday(switzerlandBERCHTOLDS_DAY, parseRuleDate(fmt.Sprint(year, "-01-02")), National, ""),
		makeHoliday(switzerlandSWISS_NATIONAL_HOLIDAY, parseRuleDate(fmt.Sprint(year, "-08-01")), National, ""),
		makeHoliday(switzerlandCHRISTMAS_DAY, parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday(switzerlandSAINT_STEPHENS_DAY, parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c switzerlandRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday(switzerlandGOOD_FRIDAY, (easter).subDays(2), National, ""),
		makeHoliday(switzerlandEASTER_MONDAY, (easter).addDay(), National, ""),
		makeHoliday(switzerlandASCENSION_DAY, (easter).addDays(39), National, ""),
		makeHoliday(switzerlandWHIT_MONDAY, (easter).addDays(50), National, "")}
}
