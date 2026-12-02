package holidays

import (
	"fmt"
)

type brazilRules struct{ ruleContext }

func (c brazilRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Dia de Ano Novo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Dia de Tiradentes", parseRuleDate(fmt.Sprint(year, "-04-21")), National, ""),
		makeHoliday("Dia do Trabalhador", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Independência do Brasil", parseRuleDate(fmt.Sprint(year, "-09-07")), National, ""),
		makeHoliday("Nossa Senhora Aparecida", parseRuleDate(fmt.Sprint(year, "-10-12")), National, ""),
		makeHoliday("Finados", parseRuleDate(fmt.Sprint(year, "-11-02")), National, ""),
		makeHoliday("Proclamação da República", parseRuleDate(fmt.Sprint(year, "-11-15")), National, ""),
		makeHoliday("Dia Nacional de Zumbi e da Consciência Negra", parseRuleDate(fmt.Sprint(year, "-11-20")), National, ""),
		makeHoliday("Natal", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year), c.regionHolidays(year))
}
func (c brazilRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Carnaval", (easter).subDays(47), National, ""),
		makeHoliday("Sexta-feira Santa", (easter).subDays(2), National, ""),
		makeHoliday("Corpus Christi", (easter).addDays(60), National, "")}
}
func (c brazilRules) regionHolidays(year int) []Holiday {
	var easter Date

	if c.region == "" {
		return []Holiday{}
	}
	easter = c.easter(year)
	switch c.region {
	case "BR-AC":
		return []Holiday{makeHoliday("Dia do Evangélico", parseRuleDate(fmt.Sprint(year, "-01-23")), Regional, "BR-AC"),
			makeHoliday("Aniversário do Acre", parseRuleDate(fmt.Sprint(year, "-06-15")), Regional, "BR-AC"),
			makeHoliday("Dia da Amazônia", parseRuleDate(fmt.Sprint(year, "-09-05")), Regional, "BR-AC"),
			makeHoliday("Tratado de Petrópolis", parseRuleDate(fmt.Sprint(year, "-11-17")), Regional, "BR-AC")}
	case "BR-AL":
		return []Holiday{makeHoliday("São João", parseRuleDate(fmt.Sprint(year, "-06-24")), Regional, "BR-AL"),
			makeHoliday("São Pedro", parseRuleDate(fmt.Sprint(year, "-06-29")), Regional, "BR-AL"),
			makeHoliday("Emancipação Política de Alagoas", parseRuleDate(fmt.Sprint(year, "-09-16")), Regional, "BR-AL")}
	case "BR-AP":
		return []Holiday{makeHoliday("São José", parseRuleDate(fmt.Sprint(year, "-03-19")), Regional, "BR-AP"),
			makeHoliday("São Tiago", parseRuleDate(fmt.Sprint(year, "-07-25")), Regional, "BR-AP"),
			makeHoliday("Criação do Estado do Amapá", parseRuleDate(fmt.Sprint(year, "-10-05")), Regional, "BR-AP")}
	case "BR-AM":
		return []Holiday{makeHoliday("Elevação do Amazonas à categoria de Província", parseRuleDate(fmt.Sprint(year, "-09-05")), Regional, "BR-AM"),
			makeHoliday("Nossa Senhora da Conceição", parseRuleDate(fmt.Sprint(year, "-12-08")), Regional, "BR-AM")}
	case "BR-BA":
		return []Holiday{makeHoliday("Independência da Bahia", parseRuleDate(fmt.Sprint(year, "-07-02")), Regional, "BR-BA")}
	case "BR-CE":
		return []Holiday{makeHoliday("São José", parseRuleDate(fmt.Sprint(year, "-03-19")), Regional, "BR-CE"),
			makeHoliday("Abolição da Escravidão no Ceará", parseRuleDate(fmt.Sprint(year, "-03-25")), Regional, "BR-CE")}
	case "BR-DF":
		return []Holiday{makeHoliday("Dia do Evangélico", parseRuleDate(fmt.Sprint(year, "-11-30")), Regional, "BR-DF")}
	case "BR-ES":
		return []Holiday{makeHoliday("Nossa Senhora da Penha", (easter).addDays(8), Regional, "BR-ES")}
	case "BR-GO":
		return []Holiday{makeHoliday("Nossa Senhora Auxiliadora", parseRuleDate(fmt.Sprint(year, "-05-24")), Regional, "BR-GO"),
			makeHoliday("Nossa Senhora de Sant'Ana", parseRuleDate(fmt.Sprint(year, "-07-26")), Regional, "BR-GO"),
			makeHoliday("Pedra Fundamental de Goiânia", parseRuleDate(fmt.Sprint(year, "-10-24")), Regional, "BR-GO")}
	case "BR-MA":
		return []Holiday{makeHoliday("Adesão do Maranhão à Independência do Brasil", parseRuleDate(fmt.Sprint(year, "-07-28")), Regional, "BR-MA"),
			makeHoliday("Nossa Senhora da Conceição", parseRuleDate(fmt.Sprint(year, "-12-08")), Regional, "BR-MA")}
	case "BR-MS":
		return []Holiday{makeHoliday("Criação do Estado de Mato Grosso do Sul", parseRuleDate(fmt.Sprint(year, "-10-11")), Regional, "BR-MS")}
	case "BR-PA":
		return []Holiday{makeHoliday("Adesão do Grão-Pará à Independência do Brasil", parseRuleDate(fmt.Sprint(year, "-08-15")), Regional, "BR-PA"),
			makeHoliday("Nossa Senhora da Conceição", parseRuleDate(fmt.Sprint(year, "-12-08")), Regional, "BR-PA")}
	case "BR-PB":
		return []Holiday{makeHoliday("Nossa Senhora das Neves", parseRuleDate(fmt.Sprint(year, "-08-05")), Regional, "BR-PB")}
	case "BR-PE":
		return []Holiday{makeHoliday("Revolução Pernambucana", parseRuleDate(fmt.Sprint(year, "-03-06")), Regional, "BR-PE"),
			makeHoliday("São João", parseRuleDate(fmt.Sprint(year, "-06-24")), Regional, "BR-PE")}
	case "BR-PI":
		return []Holiday{makeHoliday("Dia da Batalha do Jenipapo", parseRuleDate(fmt.Sprint(year, "-03-13")), Regional, "BR-PI"),
			makeHoliday("Dia do Piauí", parseRuleDate(fmt.Sprint(year, "-10-19")), Regional, "BR-PI")}
	case "BR-PR":
		return []Holiday{makeHoliday("Emancipação Política do Paraná", parseRuleDate(fmt.Sprint(year, "-12-19")), Regional, "BR-PR")}
	case "BR-RJ":
		return []Holiday{makeHoliday("São Jorge", parseRuleDate(fmt.Sprint(year, "-04-23")), Regional, "BR-RJ")}
	case "BR-RN":
		return []Holiday{makeHoliday("Dia do Rio Grande do Norte", parseRuleDate(fmt.Sprint(year, "-08-07")), Regional, "BR-RN"),
			makeHoliday("Mártires de Cunhaú e Uruaçu", parseRuleDate(fmt.Sprint(year, "-10-03")), Regional, "BR-RN")}
	case "BR-RO":
		return []Holiday{makeHoliday("Criação do Estado de Rondônia", parseRuleDate(fmt.Sprint(year, "-01-04")), Regional, "BR-RO"),
			makeHoliday("Dia do Evangélico", parseRuleDate(fmt.Sprint(year, "-06-18")), Regional, "BR-RO")}
	case "BR-RR":
		return []Holiday{makeHoliday("Criação do Estado de Roraima", parseRuleDate(fmt.Sprint(year, "-10-05")), Regional, "BR-RR")}
	case "BR-RS":
		return []Holiday{makeHoliday("Revolução Farroupilha", parseRuleDate(fmt.Sprint(year, "-09-20")), Regional, "BR-RS")}
	case "BR-SC":
		return []Holiday{makeHoliday("Criação da Capitania de Santa Catarina", parseRuleDate(fmt.Sprint(year, "-08-11")), Regional, "BR-SC"),
			makeHoliday("Santa Catarina de Alexandria", parseRuleDate(fmt.Sprint(year, "-11-25")), Regional, "BR-SC")}
	case "BR-SE":
		return []Holiday{makeHoliday("Emancipação Política de Sergipe", parseRuleDate(fmt.Sprint(year, "-07-08")), Regional, "BR-SE")}
	case "BR-SP":
		return []Holiday{makeHoliday("Revolução Constitucionalista de 1932", parseRuleDate(fmt.Sprint(year, "-07-09")), Regional, "BR-SP")}
	case "BR-TO":
		return []Holiday{makeHoliday("Nossa Senhora da Natividade", parseRuleDate(fmt.Sprint(year, "-09-08")), Regional, "BR-TO"),
			makeHoliday("Criação do Estado do Tocantins", parseRuleDate(fmt.Sprint(year, "-10-05")), Regional, "BR-TO")}
	}
	return []Holiday{}
}
