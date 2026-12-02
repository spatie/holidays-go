package holidays

import (
	"fmt"
	"math"
)

type japanRules struct{ ruleContext }

func (c japanRules) allHolidays(year int) []Holiday {
	var holidays []Holiday

	holidays = concat([]Holiday{makeHoliday("元日", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""), makeHoliday("建国記念の日", parseRuleDate(fmt.Sprint(year, "-02-11")), National, ""), makeHoliday("春分の日", c.equinox(year, 3, 20.8431), National, ""), makeHoliday("昭和の日", parseRuleDate(fmt.Sprint(year, "-04-29")), National, ""), makeHoliday("憲法記念日", parseRuleDate(fmt.Sprint(year, "-05-03")), National, ""), makeHoliday("みどりの日", parseRuleDate(fmt.Sprint(year, "-05-04")), National, ""), makeHoliday("こどもの日", parseRuleDate(fmt.Sprint(year, "-05-05")), National, ""), makeHoliday("秋分の日", c.equinox(year, 9, 23.2488), National, ""), makeHoliday("文化の日", parseRuleDate(fmt.Sprint(year, "-11-03")), National, ""), makeHoliday("勤労感謝の日", parseRuleDate(fmt.Sprint(year, "-11-23")), National, "")}, c.emperorsBirthday(year), c.variableHolidays(year))
	if year >= 2016 {
		holidays = append(holidays, makeHoliday("山の日", func() Date {
			switch year {
			case 2020:
				return parseRuleDate("2020-08-10")
			case 2021:
				return parseRuleDate("2021-08-08")
			default:
				return parseRuleDate(fmt.Sprint(year, "-08-11"))
			}
		}(), National, ""))
	}
	if year == 2019 {
		holidays = append(holidays, makeHoliday("天皇の即位の日", parseRuleDate("2019-05-01"), National, ""))
		holidays = append(holidays, makeHoliday("即位礼正殿の儀の行われる日", parseRuleDate("2019-10-22"), National, ""))
	}
	return concat(holidays, c.additionalHolidays(holidays))
}
func (c japanRules) equinox(year int, month int, base float64) Date {
	var day int

	day = int(math.Floor(((base + (0.242194 * float64((year - 1980)))) - math.Floor((float64((year - 1980)) / float64(4))))))
	return parseRuleDate(fmt.Sprintf("%d-%02d-%02d", year, month, day))
}
func (c japanRules) emperorsBirthday(year int) []Holiday {

	return func() []Holiday {
		switch true {
		case (year <= 2018):
			return []Holiday{makeHoliday("天皇誕生日", parseRuleDate(fmt.Sprint(year, "-12-23")), National, "")}
		case (year == 2019):
			return []Holiday{}
		default:
			return []Holiday{makeHoliday("天皇誕生日", parseRuleDate(fmt.Sprint(year, "-02-23")), National, "")}
		}
	}()
}
func (c japanRules) variableHolidays(year int) []Holiday {

	return []Holiday{makeHoliday("成人の日", parseRuleDate(fmt.Sprint("second monday of january ", year)), National, ""),
		makeHoliday("敬老の日", parseRuleDate(fmt.Sprint("third monday of september ", year)), National, ""),
		makeHoliday("海の日", func() Date {
			switch year {
			case 2020:
				return parseRuleDate("2020-07-23")
			case 2021:
				return parseRuleDate("2021-07-22")
			default:
				return parseRuleDate(fmt.Sprint("third monday of july ", year))
			}
		}(), National, ""),
		makeHoliday(func() string {
			if year >= 2020 {
				return "スポーツの日"
			}
			return "体育の日"
		}(), func() Date {
			switch year {
			case 2020:
				return parseRuleDate("2020-07-24")
			case 2021:
				return parseRuleDate("2021-07-23")
			default:
				return parseRuleDate(fmt.Sprint("second monday of october ", year))
			}
		}(), National, "")}
}
