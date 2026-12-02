package holidays

import (
	"fmt"
)

type ethiopiaRules struct{ ruleContext }

func (c ethiopiaRules) allHolidays(year int) []Holiday {

	return concat(c.variableHolidays(year), c.fixedHolidays(year))
}
func (c ethiopiaRules) fixedHolidays(year int) []Holiday {

	return []Holiday{makeHoliday("Ethiopian New Year", c.meskeremDate(year, 1), National, ""),
		makeHoliday("Meskel", c.meskeremDate(year, 17), National, ""),
		makeHoliday("Ethiopian Christmas", c.januaryDate(year, 7), National, ""),
		makeHoliday("Epiphany", c.timkatDate(year), National, ""),
		makeHoliday("Adwa Victory Day", parseRuleDate(fmt.Sprint(year, "-03-02")), National, ""),
		makeHoliday("May Day", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Patriots' Victory Day", parseRuleDate(fmt.Sprint(year, "-05-05")), National, ""),
		makeHoliday("Derg Downfall Day", parseRuleDate(fmt.Sprint(year, "-05-28")), National, "")}
}
func (c ethiopiaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.orthodoxEaster(year)
	return concat([]Holiday{makeHoliday("Siklet", (easter).subDays(2), National, ""),
		makeHoliday("Fasika", easter, National, "")}, c.islamicHolidays(year))
}
func (c ethiopiaRules) meskeremDate(year int, day int) Date {
	var leapShift int

	leapShift = func() int {
		if (c.createDate("Y-m-d", fmt.Sprint((year+1), "-01-01"))).isLeapYear() {
			return 1
		}
		return 0
	}()
	return (c.createDate("Y-m-d", fmt.Sprint(year, "-09-10"))).addDays((day + leapShift))
}
func (c ethiopiaRules) timkatDate(year int) Date {

	return c.januaryDate(year, 19)
}
func (c ethiopiaRules) januaryDate(year int, day int) Date {

	day += func() int {
		if (c.createDate("Y-m-d", fmt.Sprint(year, "-01-01"))).isLeapYear() {
			return 1
		}
		return 0
	}()
	return c.createDate("Y-m-d", fmt.Sprint(year, "-01-", day))
}
func (c ethiopiaRules) eidAlFitrDates() dateTable {

	return dateTable{1970: []string{"12-01"},
		1971: []string{"11-20"},
		1972: []string{"11-08"},
		1973: []string{"10-28"},
		1974: []string{"10-17"},
		1975: []string{"10-06"},
		1976: []string{"09-25"},
		1977: []string{"09-15"},
		1978: []string{"09-04"},
		1979: []string{"08-24"},
		1980: []string{"08-12"},
		1981: []string{"08-01"},
		1982: []string{"07-22"},
		1983: []string{"07-12"},
		1984: []string{"06-30"},
		1985: []string{"06-20"},
		1986: []string{"06-09"},
		1987: []string{"05-29"},
		1988: []string{"05-17"},
		1989: []string{"05-06"},
		1990: []string{"04-26"},
		1991: []string{"04-16"},
		1992: []string{"04-04"},
		1993: []string{"03-24"},
		1994: []string{"03-13"},
		1995: []string{"03-03"},
		1996: []string{"02-20"},
		1997: []string{"02-09"},
		1998: []string{"01-29"},
		1999: []string{"01-19"},
		2000: []string{"01-08",
			"12-27"},
		2001: []string{"12-16"},
		2002: []string{"12-05"},
		2003: []string{"11-25"},
		2004: []string{"11-14"},
		2005: []string{"11-03"},
		2006: []string{"10-23"},
		2007: []string{"10-12"},
		2008: []string{"09-30"},
		2009: []string{"09-20"},
		2010: []string{"09-09"},
		2011: []string{"08-30"},
		2012: []string{"08-19"},
		2013: []string{"08-08"},
		2014: []string{"07-28"},
		2015: []string{"07-17"},
		2016: []string{"07-05"},
		2017: []string{"06-25"},
		2018: []string{"06-15"},
		2019: []string{"06-04"},
		2020: []string{"05-24"},
		2021: []string{"05-13"},
		2022: []string{"05-02"},
		2023: []string{"04-21"},
		2024: []string{"04-10"},
		2025: []string{"03-30"},
		2026: []string{"03-20"},
		2027: []string{"03-09"},
		2028: []string{"02-26"},
		2029: []string{"02-14"},
		2030: []string{"02-04"},
		2031: []string{"01-24"},
		2032: []string{"01-14"},
		2033: []string{"01-02",
			"12-23"},
		2034: []string{"12-12"},
		2035: []string{"12-01"},
		2036: []string{"11-19"},
		2037: []string{"11-09"}}
}
func (c ethiopiaRules) eidAlAdhaDates() dateTable {

	return dateTable{1970: []string{"02-17"},
		1971: []string{"02-16"},
		1972: []string{"01-27"},
		1973: []string{"01-15"},
		1974: []string{"01-04",
			"12-24"},
		1975: []string{"12-13"},
		1976: []string{"12-02"},
		1977: []string{"11-22"},
		1978: []string{"11-11"},
		1979: []string{"10-31"},
		1980: []string{"10-19"},
		1981: []string{"10-08"},
		1982: []string{"09-27"},
		1983: []string{"09-17"},
		1984: []string{"09-06"},
		1985: []string{"08-26"},
		1986: []string{"08-16"},
		1987: []string{"08-05"},
		1988: []string{"07-24"},
		1989: []string{"07-13"},
		1990: []string{"07-03"},
		1991: []string{"06-23"},
		1992: []string{"06-11"},
		1993: []string{"06-01"},
		1994: []string{"05-21"},
		1995: []string{"05-10"},
		1996: []string{"04-28"},
		1997: []string{"04-18"},
		1998: []string{"04-07"},
		1999: []string{"03-28"},
		2000: []string{"03-16"},
		2001: []string{"03-05"},
		2002: []string{"02-22"},
		2003: []string{"02-11"},
		2004: []string{"02-01"},
		2005: []string{"01-20"},
		2006: []string{"01-10",
			"12-31"},
		2007: []string{"12-20"},
		2008: []string{"12-08"},
		2009: []string{"11-27"},
		2010: []string{"11-16"},
		2011: []string{"11-06"},
		2012: []string{"10-25"},
		2013: []string{"10-15"},
		2014: []string{"10-04"},
		2015: []string{"09-23"},
		2016: []string{"09-12"},
		2017: []string{"09-01"},
		2018: []string{"08-21"},
		2019: []string{"08-11"},
		2020: []string{"07-31"},
		2021: []string{"07-20"},
		2022: []string{"07-09"},
		2023: []string{"06-28"},
		2024: []string{"06-16"},
		2025: []string{"06-06"},
		2026: []string{"05-27"},
		2027: []string{"05-16"},
		2028: []string{"05-05"},
		2029: []string{"04-24"},
		2030: []string{"04-13"},
		2031: []string{"04-02"},
		2032: []string{"03-22"},
		2033: []string{"03-11"},
		2034: []string{"03-01"},
		2035: []string{"02-18"},
		2036: []string{"02-07"},
		2037: []string{"01-26"}}
}
func (c ethiopiaRules) prophetMuhammadBirthdayDates() dateTable {

	return dateTable{1970: []string{"05-18"},
		1971: []string{"05-08"},
		1972: []string{"04-26"},
		1973: []string{"04-15"},
		1974: []string{"04-05"},
		1975: []string{"03-25"},
		1976: []string{"03-13"},
		1977: []string{"03-03"},
		1978: []string{"02-20"},
		1979: []string{"02-10"},
		1980: []string{"01-30"},
		1981: []string{"01-18"},
		1982: []string{"01-08"},
		1983: []string{"12-17"},
		1984: []string{"12-06"},
		1985: []string{"11-25"},
		1986: []string{"11-15"},
		1987: []string{"11-04"},
		1988: []string{"10-23"},
		1989: []string{"10-13"},
		1990: []string{"10-02"},
		1991: []string{"09-21"},
		1992: []string{"09-10"},
		1993: []string{"08-30"},
		1994: []string{"08-19"},
		1995: []string{"08-09"},
		1996: []string{"07-28"},
		1997: []string{"07-18"},
		1998: []string{"07-07"},
		1999: []string{"06-26"},
		2000: []string{"06-15"},
		2001: []string{"06-04"},
		2002: []string{"05-24"},
		2003: []string{"05-14"},
		2004: []string{"05-02"},
		2005: []string{"04-21"},
		2006: []string{"04-11"},
		2007: []string{"03-31"},
		2008: []string{"03-20"},
		2009: []string{"03-09"},
		2010: []string{"02-26"},
		2011: []string{"02-16"},
		2012: []string{"02-05"},
		2013: []string{"01-24"},
		2014: []string{"01-13"},
		2015: []string{"12-23"},
		2016: []string{"12-12"},
		2017: []string{"12-01"},
		2018: []string{"11-20"},
		2019: []string{"11-09"},
		2020: []string{"10-29"},
		2021: []string{"10-21"},
		2022: []string{"10-08"},
		2023: []string{"09-27"},
		2024: []string{"09-15"},
		2025: []string{"09-05"},
		2026: []string{"08-25"},
		2027: []string{"08-15"},
		2028: []string{"08-03"},
		2029: []string{"07-25"},
		2030: []string{"07-14"},
		2031: []string{"07-03"},
		2032: []string{"06-21"},
		2033: []string{"06-10"},
		2034: []string{"05-31"},
		2035: []string{"05-21"},
		2036: []string{"05-09"},
		2037: []string{"04-29"}}
}
func (c ethiopiaRules) islamicHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Mawlid", c.prophetMuhammadBirthday(year), Religious, "")}, c.singleDayIslamicHolidays("Eid al-Adha", c.eidAlAdhaDates(), year), c.singleDayIslamicHolidays("Eid al-Fitr", c.eidAlFitrDates(), year))
}
func (c ethiopiaRules) prophetMuhammadBirthday(year int) Date {
	return c.getSingleDayHoliday(c.prophetMuhammadBirthdayDates(), year)
}
