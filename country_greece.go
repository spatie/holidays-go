package holidays

import (
	"fmt"
)

type greeceRules struct{ ruleContext }

func (c greeceRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Πρωτοχρονιά", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Θεοφάνια", parseRuleDate(fmt.Sprint(year, "-01-06")), National, ""),
		makeHoliday("25η Μαρτίου", parseRuleDate(fmt.Sprint(year, "-03-25")), National, ""),
		makeHoliday("Δεκαπενταύγουστος", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("28η Οκτωβρίου", parseRuleDate(fmt.Sprint(year, "-10-28")), National, ""),
		makeHoliday("Χριστούγεννα", parseRuleDate(fmt.Sprint(year, "-12-25")), National, ""),
		makeHoliday("Σύναξη της Θεοτόκου", parseRuleDate(fmt.Sprint(year, "-12-26")), National, "")}, c.variableHolidays(year))
}
func (c greeceRules) variableHolidays(year int) []Holiday {
	var orthodoxEaster Date

	var megaliTetarti Date

	var megaliPempti Date

	var megaliParaskevi Date

	var megaloSavvato Date

	var deuteraPasha Date

	var protomagia Date

	var moveProtomagia []Date

	orthodoxEaster = c.orthodoxEaster(year)
	megaliTetarti = (orthodoxEaster).subDays(4)
	megaliPempti = (orthodoxEaster).subDays(3)
	megaliParaskevi = (orthodoxEaster).subDays(2)
	megaloSavvato = (orthodoxEaster).subDay()
	deuteraPasha = (orthodoxEaster).addDay()
	protomagia = ruleDate(year, 5, 1)
	moveProtomagia = []Date{megaliTetarti,
		megaliPempti,
		megaliParaskevi,
		megaloSavvato,
		orthodoxEaster,
		deuteraPasha}
	if contains(moveProtomagia, protomagia) {
		protomagia = (orthodoxEaster).addDays(2)
	}
	if (protomagia).isSunday() {
		protomagia = (protomagia).addDay()
	}
	return []Holiday{makeHoliday("Καθαρά Δευτέρα", (orthodoxEaster).subDays(48), National, ""),
		makeHoliday("Πρωτομαγιά", protomagia, National, ""),
		makeHoliday("Μεγάλη Παρασκευή", megaliParaskevi, National, ""),
		makeHoliday("Κυριακή του Πάσχα", orthodoxEaster, National, ""),
		makeHoliday("Δευτέρα του Πάσχα", deuteraPasha, National, ""),
		makeHoliday("Αγίου Πνεύματος", (orthodoxEaster).addDays(50), National, "")}
}
