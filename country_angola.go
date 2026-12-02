package holidays

import (
	"fmt"
)

type angolaRules struct{ ruleContext }

func (c angolaRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Dia de Ano Novo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Dia do Inicio da Luta Armada de Libertação Nacional", parseRuleDate(fmt.Sprint(year, "-02-04")), National, ""),
		makeHoliday("Dia Internacional da Mulher", parseRuleDate(fmt.Sprint(year, "-03-08")), National, ""),
		makeHoliday("Dia da Paz", parseRuleDate(fmt.Sprint(year, "-04-04")), National, ""),
		makeHoliday("Dia Internacional do Trabalhador", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Dia do Fundador da Nação e do Herói Nacional", parseRuleDate(fmt.Sprint(year, "-09-17")), National, ""),
		makeHoliday("Dia dos Finados", parseRuleDate(fmt.Sprint(year, "-11-02")), National, ""),
		makeHoliday("Dia da Independência Nacional", parseRuleDate(fmt.Sprint(year, "-11-11")), National, ""),
		makeHoliday("Dia do Natal", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year))
}
func (c angolaRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Carnaval", (easter).subDays(47), National, ""),
		makeHoliday("Sexta Feira Santa", (easter).subDays(2), National, ""),
		makeHoliday("Páscoa", easter, National, "")}
}
