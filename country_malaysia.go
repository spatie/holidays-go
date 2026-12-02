package holidays

import (
	"fmt"
)

type malaysiaRules struct{ ruleContext }

var malaysiaREGIONS = []string{"jhr",
	"kdh",
	"ktn",
	"kul",
	"lbn",
	"mlk",
	"nsn",
	"phg",
	"png",
	"prk",
	"pls",
	"pjy",
	"sbh",
	"swk",
	"sgr",
	"trg"}
var malaysiahariWesak = dateTable{2020: []string{"05-07"},
	2021: []string{"05-26"},
	2022: []string{"05-15"},
	2023: []string{"05-04"},
	2024: []string{"05-22"},
	2025: []string{"05-12"},
	2026: []string{"05-31"}}
var malaysiahariThaipusam = dateTable{2020: []string{"02-08"},
	2021: []string{"01-28"},
	2022: []string{"01-18"},
	2023: []string{"02-04"},
	2024: []string{"01-25"},
	2025: []string{"02-11"},
	2026: []string{"02-01"}}
var malaysiahariDeepavali = dateTable{2020: []string{"11-14"},
	2021: []string{"11-04"},
	2022: []string{"10-24"},
	2023: []string{"11-13"},
	2024: []string{"11-01"},
	2025: []string{"10-20"},
	2026: []string{"11-08"}}

func (c malaysiaRules) eidAlFitrDates() dateTable {

	return dateTable{}
}
func (c malaysiaRules) eidAlAdhaDates() dateTable {

	return dateTable{}
}
func (c malaysiaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Hari Pekerja", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Hari Kebangsaan", parseRuleDate(fmt.Sprint(year, "-08-31")), National, ""),
		makeHoliday("Hari Malaysia", parseRuleDate(fmt.Sprint(year, "-09-16")), National, ""),
		makeHoliday("Hari Krismas", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year), c.regionHolidays(year))
}
func (c malaysiaRules) variableHolidays(year int) []Holiday {
	var holidays []Holiday

	var chineseNewYear1 Date

	var chineseNewYear2 Date

	var rayaAidilfitri Date

	var rayaAidilfitri2 Date

	var hariWesak Date

	var rayaAidiladha Date

	var awalMuharram Date

	var maulidurRasul Date

	var hariKeputeraanYDP Date

	holidays = []Holiday{}
	chineseNewYear1 = c.chineseToGregorianDate("01-01", year)
	holidays = append(holidays, makeHoliday("Tahun Baru Cina", chineseNewYear1, National, ""))
	chineseNewYear2 = c.chineseToGregorianDate("01-02", year)
	holidays = append(holidays, makeHoliday("Tahun Baru Cina Hari Kedua", chineseNewYear2, National, ""))
	rayaAidilfitri = c.islamicToGregorianDate("10-01", year)
	holidays = append(holidays, makeHoliday("Hari Raya Aidilfitri", rayaAidilfitri, Religious, ""))
	rayaAidilfitri2 = c.islamicToGregorianDate("10-02", year)
	holidays = append(holidays, makeHoliday("Hari Raya Aidilfitri Hari Kedua", rayaAidilfitri2, Religious, ""))
	hariWesak = c.hariWesak(year)
	if !(hariWesak).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Wesak", hariWesak, National, ""))
	}
	rayaAidiladha = c.islamicToGregorianDate("12-10", year)
	holidays = append(holidays, makeHoliday("Hari Raya Aidiladha", rayaAidiladha, Religious, ""))
	awalMuharram = c.islamicToGregorianDate("01-01", year, true)
	holidays = append(holidays, makeHoliday("Awal Muharram", awalMuharram, Religious, ""))
	maulidurRasul = c.islamicToGregorianDate("03-12", year, true)
	holidays = append(holidays, makeHoliday("Maulidur Rasul", maulidurRasul, Religious, ""))
	hariKeputeraanYDP = c.hariKeputeraanYDP(year)
	if !(hariKeputeraanYDP).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Keputeraan Yang Di-Pertuan Agong", hariKeputeraanYDP, National, ""))
	}
	return holidays
}
func (c malaysiaRules) regionHolidays(year int) []Holiday {

	return c.holidaysByRegion(year)
}
func (c malaysiaRules) holidaysByRegion(year int) []Holiday {
	var holidays []Holiday

	holidays = func() []Holiday {
		switch c.region {
		case "jhr":
			return c.regionJohor(year)
		case "kdh":
			return c.regionKedah(year)
		case "ktn":
			return c.regionKelantan(year)
		case "kul":
			return c.regionKualaLumpur(year)
		case "lbn":
			return c.regionLabuan(year)
		case "mlk":
			return c.regionMelaka(year)
		case "nsn":
			return c.regionNegeri9(year)
		case "phg":
			return c.regionPahang(year)
		case "png":
			return c.regionPenang(year)
		case "prk":
			return c.regionPerak(year)
		case "pls":
			return c.regionPerlis(year)
		case "pjy":
			return c.regionPutrajaya(year)
		case "sbh":
			return c.regionSabah(year)
		case "swk":
			return c.regionSarawak(year)
		case "sgr":
			return c.regionSelangor(year)
		case "trg":
			return c.regionTerengganu(year)
		default:
			return concat(c.regionJohor(year), c.regionKedah(year), c.regionKelantan(year), c.regionKualaLumpur(year), c.regionLabuan(year), c.regionMelaka(year), c.regionNegeri9(year), c.regionPahang(year), c.regionPenang(year), c.regionPerak(year), c.regionPerlis(year), c.regionPutrajaya(year), c.regionSabah(year), c.regionSarawak(year), c.regionSelangor(year), c.regionTerengganu(year))
		}
	}()
	return c.uniqueHolidays(holidays)
}
func (c malaysiaRules) regionJohor(year int) []Holiday {
	var holidays []Holiday

	var hariThaipusam Date

	var awalRamadan Date

	var hariDeepavali Date

	var hariHolJohor Date

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("Hari Keputeraan Sultan Johor", parseRuleDate(fmt.Sprint(year, "-03-23")), Regional, "jhr"))
	hariThaipusam = c.hariThaipusam(year)
	if !(hariThaipusam).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Thaipusam", hariThaipusam, Regional, "jhr"))
	}
	awalRamadan = c.islamicToGregorianDate("09-01", year)
	holidays = append(holidays, makeHoliday("Awal Ramadan", awalRamadan, Regional, "jhr"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "jhr"))
	}
	hariHolJohor = func() Date {
		switch year {
		case 2020:
			return ruleDate(year, 9, 24)
		case 2021:
			return ruleDate(year, 9, 13)
		case 2022:
			return ruleDate(year, 9, 3)
		case 2023:
			return ruleDate(year, 8, 23)
		case 2024:
			return ruleDate(year, 8, 11)
		case 2025:
			return ruleDate(year, 7, 31)
		case 2026:
			return ruleDate(year, 7, 21)
		default:
			return Date{}
		}
	}()
	if !(hariHolJohor).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Hol Johor", hariHolJohor, Regional, "jhr"))
	}
	return holidays
}
func (c malaysiaRules) regionKedah(year int) []Holiday {
	var holidays []Holiday

	var hariThaipusam Date

	var israkMikraj Date

	var awalRamadan Date

	var rayaAidiladha2 Date

	var hariDeepavali Date

	holidays = []Holiday{}
	hariThaipusam = c.hariThaipusam(year)
	if !(hariThaipusam).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Thaipusam", hariThaipusam, Regional, "kdh"))
	}
	israkMikraj = c.islamicToGregorianDate("07-27", year)
	holidays = append(holidays, makeHoliday("Israk dan Mikraj", israkMikraj, Regional, "kdh"))
	awalRamadan = c.islamicToGregorianDate("09-01", year)
	holidays = append(holidays, makeHoliday("Awal Ramadan", awalRamadan, Regional, "kdh"))
	holidays = append(holidays, makeHoliday("Hari Keputeraan Sultan Kedah", parseRuleDate(fmt.Sprint("third sunday of june ", year)), Regional, "kdh"))
	rayaAidiladha2 = c.islamicToGregorianDate("12-11", year)
	holidays = append(holidays, makeHoliday("Hari Raya Aidiladha Hari Kedua", rayaAidiladha2, Regional, "kdh"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "kdh"))
	}
	return holidays
}
func (c malaysiaRules) regionKelantan(year int) []Holiday {
	var holidays []Holiday

	var nurulAlQuran Date

	var hariArafah Date

	var rayaAidiladha2 Date

	var hariDeepavali Date

	var kingBirthday Date

	var kingBirthdaySecondDay Date

	holidays = []Holiday{}
	nurulAlQuran = c.islamicToGregorianDate("09-17", year)
	holidays = append(holidays, makeHoliday("Hari Nurul Al-Quran", nurulAlQuran, Regional, "ktn"))
	hariArafah = c.islamicToGregorianDate("12-09", year)
	holidays = append(holidays, makeHoliday("Hari Arafah", hariArafah, Regional, "ktn"))
	rayaAidiladha2 = c.islamicToGregorianDate("12-11", year)
	holidays = append(holidays, makeHoliday("Hari Raya Aidiladha Hari Kedua", rayaAidiladha2, Regional, "ktn"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "ktn"))
	}
	kingBirthday = func() Date {
		switch true {
		case contains(intRange(2010, 2022), year):
			return ruleDate(year, 11, 11)
		case contains(intRange(2023, 2026), year):
			return ruleDate(year, 9, 29)
		default:
			return Date{}
		}
	}()
	if !(kingBirthday).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Keputeraan Sultan Kelantan", kingBirthday, Regional, "ktn"))
	}
	kingBirthdaySecondDay = func() Date {
		switch true {
		case contains(intRange(2010, 2022), year):
			return ruleDate(year, 11, 12)
		case contains(intRange(2023, 2026), year):
			return ruleDate(year, 9, 30)
		default:
			return Date{}
		}
	}()
	if !(kingBirthdaySecondDay).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Keputeraan Sultan Kelantan Hari Kedua", kingBirthdaySecondDay, Regional, "ktn"))
	}
	return holidays
}
func (c malaysiaRules) regionKualaLumpur(year int) []Holiday {
	var holidays []Holiday

	var hariThaipusam Date

	var nurulAlQuran Date

	var hariDeepavali Date

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("Tahun Baru", parseRuleDate(fmt.Sprint(year, "-01-01")), Regional, "kul"))
	hariThaipusam = c.hariThaipusam(year)
	if !(hariThaipusam).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Thaipusam", hariThaipusam, Regional, "kul"))
	}
	holidays = append(holidays, makeHoliday("Hari Wilayah Persekutuan", c.hariWilayah(year), Regional, "kul"))
	nurulAlQuran = c.islamicToGregorianDate("09-17", year)
	holidays = append(holidays, makeHoliday("Hari Nurul Al-Quran", nurulAlQuran, Regional, "kul"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "kul"))
	}
	return holidays
}
func (c malaysiaRules) regionLabuan(year int) []Holiday {
	var holidays []Holiday

	var pestaKaamatan Date

	var nurulAlQuran Date

	var hariDeepavali Date

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("Tahun Baru", parseRuleDate(fmt.Sprint(year, "-01-01")), Regional, "lbn"))
	holidays = append(holidays, makeHoliday("Hari Wilayah Persekutuan", c.hariWilayah(year), Regional, "lbn"))
	pestaKaamatan = c.pestaKaamatan(year)
	holidays = append(holidays, makeHoliday("Pesta Kaamatan", pestaKaamatan, Regional, "lbn"))
	holidays = append(holidays, makeHoliday("Pesta Kaamatan Hari Kedua", (pestaKaamatan).addDay(), Regional, "lbn"))
	nurulAlQuran = c.islamicToGregorianDate("09-17", year)
	holidays = append(holidays, makeHoliday("Hari Nurul Al-Quran", nurulAlQuran, Regional, "lbn"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "lbn"))
	}
	return holidays
}
func (c malaysiaRules) regionMelaka(year int) []Holiday {
	var holidays []Holiday

	var awalRamadan Date

	var hariDeepavali Date

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("Tahun Baru", parseRuleDate(fmt.Sprint(year, "-01-01")), Regional, "mlk"))
	awalRamadan = c.islamicToGregorianDate("09-01", year)
	holidays = append(holidays, makeHoliday("Awal Ramadan", awalRamadan, Regional, "mlk"))
	holidays = append(holidays, makeHoliday("Hari Perisytiharan Melaka Sebagai Bandaraya Bersejarah", parseRuleDate(fmt.Sprint(year, "-04-15")), Regional, "mlk"))
	holidays = append(holidays, makeHoliday("Harijadi Yang di-Pertua Negeri Melaka", parseRuleDate(fmt.Sprint(year, "-08-24")), Regional, "mlk"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "mlk"))
	}
	return holidays
}
func (c malaysiaRules) regionNegeri9(year int) []Holiday {
	var holidays []Holiday

	var hariThaipusam Date

	var israkMikraj Date

	var hariDeepavali Date

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("Tahun Baru", parseRuleDate(fmt.Sprint(year, "-01-01")), Regional, "nsn"))
	hariThaipusam = c.hariThaipusam(year)
	if !(hariThaipusam).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Thaipusam", hariThaipusam, Regional, "nsn"))
	}
	israkMikraj = c.islamicToGregorianDate("07-27", year)
	holidays = append(holidays, makeHoliday("Israk dan Mikraj", israkMikraj, Regional, "nsn"))
	holidays = append(holidays, makeHoliday("Hari Keputeraan Yang Di-Pertuan Besar Negeri Sembilan", parseRuleDate(fmt.Sprint(year, "-01-14")), Regional, "nsn"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "nsn"))
	}
	return holidays
}
func (c malaysiaRules) regionPahang(year int) []Holiday {
	var holidays []Holiday

	var nurulAlQuran Date

	var hariDeepavali Date

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("Tahun Baru", parseRuleDate(fmt.Sprint(year, "-01-01")), Regional, "phg"))
	nurulAlQuran = c.islamicToGregorianDate("09-17", year)
	holidays = append(holidays, makeHoliday("Hari Nurul Al-Quran", nurulAlQuran, Regional, "phg"))
	holidays = append(holidays, makeHoliday("Hari Hol Pahang", parseRuleDate(fmt.Sprint(year, "-05-22")), Regional, "phg"))
	holidays = append(holidays, makeHoliday("Hari Keputeraan Sultan Pahang", parseRuleDate(fmt.Sprint(year, "-07-30")), Regional, "phg"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "phg"))
	}
	return holidays
}
func (c malaysiaRules) regionPenang(year int) []Holiday {
	var holidays []Holiday

	var hariThaipusam Date

	var nurulAlQuran Date

	var hariDeepavali Date

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("Tahun Baru", parseRuleDate(fmt.Sprint(year, "-01-01")), Regional, "png"))
	hariThaipusam = c.hariThaipusam(year)
	if !(hariThaipusam).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Thaipusam", hariThaipusam, Regional, "png"))
	}
	nurulAlQuran = c.islamicToGregorianDate("09-17", year)
	holidays = append(holidays, makeHoliday("Hari Nurul Al-Quran", nurulAlQuran, Regional, "png"))
	holidays = append(holidays, makeHoliday("Hari Bandar Warisan Dunia Georgetown", parseRuleDate(fmt.Sprint(year, "-07-07")), Regional, "png"))
	holidays = append(holidays, makeHoliday("Harijadi Yang di-Pertua Negeri Pulau Pinang", parseRuleDate(fmt.Sprint("second saturday of july ", year)), Regional, "png"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "png"))
	}
	return holidays
}
func (c malaysiaRules) regionPerak(year int) []Holiday {
	var holidays []Holiday

	var hariThaipusam Date

	var nurulAlQuran Date

	var hariDeepavali Date

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("Tahun Baru", parseRuleDate(fmt.Sprint(year, "-01-01")), Regional, "prk"))
	hariThaipusam = c.hariThaipusam(year)
	if !(hariThaipusam).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Thaipusam", hariThaipusam, Regional, "prk"))
	}
	nurulAlQuran = c.islamicToGregorianDate("09-17", year)
	holidays = append(holidays, makeHoliday("Hari Nurul Al-Quran", nurulAlQuran, Regional, "prk"))
	holidays = append(holidays, makeHoliday("Hari Keputeraan Sultan Perak", parseRuleDate(fmt.Sprint("first friday of november ", year)), Regional, "prk"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "prk"))
	}
	return holidays
}
func (c malaysiaRules) regionPerlis(year int) []Holiday {
	var holidays []Holiday

	var israkMikraj Date

	var nurulAlQuran Date

	var rayaAidiladha2 Date

	var hariDeepavali Date

	holidays = []Holiday{}
	israkMikraj = c.islamicToGregorianDate("07-27", year)
	holidays = append(holidays, makeHoliday("Israk dan Mikraj", israkMikraj, Regional, "pls"))
	nurulAlQuran = c.islamicToGregorianDate("09-17", year)
	holidays = append(holidays, makeHoliday("Hari Nurul Al-Quran", nurulAlQuran, Regional, "pls"))
	holidays = append(holidays, makeHoliday("Hari Keputeraan Raja Perlis", parseRuleDate(fmt.Sprint(year, "-05-17")), Regional, "pls"))
	rayaAidiladha2 = c.islamicToGregorianDate("12-11", year)
	holidays = append(holidays, makeHoliday("Hari Raya Aidiladha Hari Kedua", rayaAidiladha2, Regional, "pls"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "pls"))
	}
	return holidays
}
func (c malaysiaRules) regionPutrajaya(year int) []Holiday {
	var holidays []Holiday

	var hariThaipusam Date

	var nurulAlQuran Date

	var hariDeepavali Date

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("Tahun Baru", parseRuleDate(fmt.Sprint(year, "-01-01")), Regional, "pjy"))
	hariThaipusam = c.hariThaipusam(year)
	if !(hariThaipusam).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Thaipusam", hariThaipusam, Regional, "pjy"))
	}
	holidays = append(holidays, makeHoliday("Hari Wilayah Persekutuan", c.hariWilayah(year), Regional, "pjy"))
	nurulAlQuran = c.islamicToGregorianDate("09-17", year)
	holidays = append(holidays, makeHoliday("Hari Nurul Al-Quran", nurulAlQuran, Regional, "pjy"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "pjy"))
	}
	return holidays
}
func (c malaysiaRules) regionSabah(year int) []Holiday {
	var holidays []Holiday

	var pestaKaamatan Date

	var goodFriday Date

	var hariDeepavali Date

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("Tahun Baru", parseRuleDate(fmt.Sprint(year, "-01-01")), Regional, "sbh"))
	pestaKaamatan = c.pestaKaamatan(year)
	holidays = append(holidays, makeHoliday("Pesta Kaamatan", pestaKaamatan, Regional, "sbh"))
	holidays = append(holidays, makeHoliday("Pesta Kaamatan Hari Kedua", (pestaKaamatan).addDays(1), Regional, "sbh"))
	goodFriday = c.goodFriday(year)
	holidays = append(holidays, makeHoliday("Good Friday", goodFriday, Regional, "sbh"))
	holidays = append(holidays, makeHoliday("Harijadi Yang di-Pertua Negeri Sabah", parseRuleDate(fmt.Sprint("first saturday of october ", year)), Regional, "sbh"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "sbh"))
	}
	holidays = append(holidays, makeHoliday("Hari Natal", parseRuleDate(fmt.Sprint(year, "-12-24")), Regional, "sbh"))
	return holidays
}
func (c malaysiaRules) regionSarawak(year int) []Holiday {
	var holidays []Holiday

	var goodFriday Date

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("Tahun Baru", parseRuleDate(fmt.Sprint(year, "-01-01")), Regional, "swk"))
	holidays = append(holidays, makeHoliday("Hari Sarawak", parseRuleDate(fmt.Sprint(year, "-07-22")), Regional, "swk"))
	holidays = append(holidays, makeHoliday("Hari Gawai", parseRuleDate(fmt.Sprint(year, "-06-01")), Regional, "swk"))
	holidays = append(holidays, makeHoliday("Hari Gawai Kedua", parseRuleDate(fmt.Sprint(year, "-06-02")), Regional, "swk"))
	holidays = append(holidays, makeHoliday("Harijadi Yang di-Pertua Negeri Sarawak", parseRuleDate(fmt.Sprint("second saturday of october ", year)), Regional, "swk"))
	goodFriday = c.goodFriday(year)
	holidays = append(holidays, makeHoliday("Good Friday", goodFriday, Regional, "swk"))
	return holidays
}
func (c malaysiaRules) regionSelangor(year int) []Holiday {
	var holidays []Holiday

	var hariThaipusam Date

	var nurulAlQuran Date

	var hariDeepavali Date

	holidays = []Holiday{}
	holidays = append(holidays, makeHoliday("Tahun Baru", parseRuleDate(fmt.Sprint(year, "-01-01")), Regional, "sgr"))
	hariThaipusam = c.hariThaipusam(year)
	if !(hariThaipusam).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Thaipusam", hariThaipusam, Regional, "sgr"))
	}
	nurulAlQuran = c.islamicToGregorianDate("09-17", year)
	holidays = append(holidays, makeHoliday("Hari Nurul Al-Quran", nurulAlQuran, Regional, "sgr"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "sgr"))
	}
	holidays = append(holidays, makeHoliday("Hari Keputeraan Sultan Selangor", parseRuleDate(fmt.Sprint(year, "-12-11")), Regional, "sgr"))
	return holidays
}
func (c malaysiaRules) regionTerengganu(year int) []Holiday {
	var holidays []Holiday

	var israkMikraj Date

	var nurulAlQuran Date

	var hariArafah Date

	var rayaAidiladha2 Date

	var hariDeepavali Date

	holidays = []Holiday{}
	israkMikraj = c.islamicToGregorianDate("07-27", year)
	holidays = append(holidays, makeHoliday("Israk dan Mikraj", israkMikraj, Regional, "trg"))
	holidays = append(holidays, makeHoliday("Hari Ulang Tahun Pertabalan Sultan Terengganu", parseRuleDate(fmt.Sprint(year, "-03-04")), Regional, "trg"))
	nurulAlQuran = c.islamicToGregorianDate("09-17", year)
	holidays = append(holidays, makeHoliday("Hari Nurul Al-Quran", nurulAlQuran, Regional, "trg"))
	holidays = append(holidays, makeHoliday("Hari Keputeraan Sultan Terengganu", parseRuleDate(fmt.Sprint(year, "-04-26")), Regional, "trg"))
	hariArafah = c.islamicToGregorianDate("12-09", year)
	holidays = append(holidays, makeHoliday("Hari Arafah", hariArafah, Regional, "trg"))
	rayaAidiladha2 = c.islamicToGregorianDate("12-11", year)
	holidays = append(holidays, makeHoliday("Hari Raya Aidiladha Hari Kedua", rayaAidiladha2, Regional, "trg"))
	hariDeepavali = c.hariDeepavali(year)
	if !(hariDeepavali).IsZero() {
		holidays = append(holidays, makeHoliday("Hari Deepavali", hariDeepavali, Regional, "trg"))
	}
	return holidays
}
func (c malaysiaRules) hariWilayah(year int) Date {

	return ruleDate(year, 2, 1)
}
func (c malaysiaRules) pestaKaamatan(year int) Date {

	return ruleDate(year, 5, 30)
}
func (c malaysiaRules) goodFriday(year int) Date {
	var easter Date

	easter = c.easter(year)
	return (easter).subDays(2)
}
func (c malaysiaRules) hariKeputeraanYDP(year int) Date {

	return func() Date {
		switch true {
		case contains(intRange(2001, 2026), year):
			return parseRuleDate(fmt.Sprint("first saturday of october ", year))
		default:
			return Date{}
		}
	}()
}
func (c malaysiaRules) hariWesak(year int) Date {
	var date string

	date = optionalTableValue(malaysiahariWesak, year)
	return func() Date {
		if (date) != "" {
			return parseRuleDate(fmt.Sprint(year, "-", date))
		}
		return Date{}
	}()
}
func (c malaysiaRules) hariThaipusam(year int) Date {
	var date string

	date = optionalTableValue(malaysiahariThaipusam, year)
	return func() Date {
		if (date) != "" {
			return parseRuleDate(fmt.Sprint(year, "-", date))
		}
		return Date{}
	}()
}
func (c malaysiaRules) hariDeepavali(year int) Date {
	var date string

	date = optionalTableValue(malaysiahariDeepavali, year)
	return func() Date {
		if (date) != "" {
			return parseRuleDate(fmt.Sprint(year, "-", date))
		}
		return Date{}
	}()
}
