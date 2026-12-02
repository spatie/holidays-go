package holidays

import (
	"fmt"
)

type portugalRules struct{ ruleContext }

func (c portugalRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Dia de Ano Novo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Dia da Liberdade", parseRuleDate(fmt.Sprint(year, "-04-25")), National, ""),
		makeHoliday("Dia do Trabalhador", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Dia de Portugal", parseRuleDate(fmt.Sprint(year, "-06-10")), National, ""),
		makeHoliday("Assunção da Nossa Senhora", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Implantação da República", parseRuleDate(fmt.Sprint(year, "-10-05")), National, ""),
		makeHoliday("Dia de Todos os Santos", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Restauração da Independência", parseRuleDate(fmt.Sprint(year, "-12-01")), National, ""),
		makeHoliday("Imaculada Conceição", parseRuleDate(fmt.Sprint(year, "-12-08")), National, ""),
		makeHoliday("Natal", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year), c.regionHolidays(year))
}
func (c portugalRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Páscoa", easter, National, ""),
		makeHoliday("Sexta-feira Santa", (easter).subDays(2), National, ""),
		makeHoliday("Corpo de Deus", (easter).addDays(60), National, "")}
}
func (c portugalRules) regionHolidays(year int) []Holiday {

	if c.region == "" {
		return []Holiday{}
	}
	return func() []Holiday {
		switch c.region[3 : 3+2] {
		case "01":
			return c.getAveiroHolidays(year)
		case "02":
			return c.getBejaHolidays(year)
		case "03":
			return c.getBragaHolidays(year)
		case "04":
			return c.getBragancaHolidays(year)
		case "05":
			return c.getCasteloBrancoHolidays(year)
		case "06":
			return c.getCoimbraHolidays(year)
		case "07":
			return c.getEvoraHolidays(year)
		case "08":
			return c.getFaroHolidays(year)
		case "09":
			return c.getGuardaHolidays(year)
		case "10":
			return c.getLeiriaHolidays(year)
		case "11":
			return c.getLisboaHolidays(year)
		case "12":
			return c.getPortalegreHolidays(year)
		case "13":
			return c.getPortoHolidays(year)
		case "14":
			return c.getSantaremHolidays(year)
		case "15":
			return c.getSetubalHolidays(year)
		case "16":
			return c.getVianaDoCasteloHolidays(year)
		case "17":
			return c.getVilaRealHolidays(year)
		case "18":
			return c.getViseuHolidays(year)
		case "31", "32":
			return c.getMadeiraHolidays(year)
		case "41", "42", "43", "44", "45", "46", "47", "48", "49":
			return c.getAcoresHolidays(year)
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getEasterBasedDate(year int, days int) Date {

	return (c.easter(year)).addDays(days)
}
func (c portugalRules) getSegundaFeiraDePascoaHoliday(year int) Holiday {

	return makeHoliday("Segunda-feira de Páscoa", c.getEasterBasedDate(year, 1), Regional, c.region)
}
func (c portugalRules) getQuintaFeiraDaAscensaoHoliday(year int) Holiday {

	return makeHoliday("Quinta-feira da Ascensão", c.getEasterBasedDate(year, 39), Regional, c.region)
}
func (c portugalRules) getSantoAntonioHoliday(year int) Holiday {

	return makeHoliday("Santo António", parseRuleDate(fmt.Sprint(year, "-06-13")), Regional, c.region)
}
func (c portugalRules) getSaoJoaoHoliday(year int) Holiday {

	return makeHoliday("São João Baptista", parseRuleDate(fmt.Sprint(year, "-06-24")), Regional, c.region)
}
func (c portugalRules) getSaoPedroHoliday(year int) Holiday {

	return makeHoliday("São Pedro", parseRuleDate(fmt.Sprint(year, "-06-29")), Regional, c.region)
}
func (c portugalRules) getSaoVicenteHoliday(year int) Holiday {

	return makeHoliday("São Vicente", parseRuleDate(fmt.Sprint(year, "-01-22")), Regional, c.region)
}
func (c portugalRules) getSaoJoseHoliday(year int) Holiday {

	return makeHoliday("São José", parseRuleDate(fmt.Sprint(year, "-03-19")), Regional, c.region)
}
func (c portugalRules) getSaoBentoHoliday(year int) Holiday {

	return makeHoliday("São Bento", parseRuleDate(fmt.Sprint(year, "-07-11")), Regional, c.region)
}
func (c portugalRules) getSantaMariaMadalenaHoliday(year int) Holiday {

	return makeHoliday("Santa Maria Madalena", parseRuleDate(fmt.Sprint(year, "-07-22")), Regional, c.region)
}
func (c portugalRules) getSaoTiagoHoliday(year int) Holiday {

	return makeHoliday("São Tiago", parseRuleDate(fmt.Sprint(year, "-07-25")), Regional, c.region)
}
func (c portugalRules) getSaoLourencoHoliday(year int) Holiday {

	return makeHoliday("São Lourenço", parseRuleDate(fmt.Sprint(year, "-08-10")), Regional, c.region)
}
func (c portugalRules) getNossaSenhoraDoSocorroHoliday(year int) Holiday {

	return makeHoliday("Nossa Senhora do Socorro", parseRuleDate(fmt.Sprint(year, "-08-16")), Regional, c.region)
}
func (c portugalRules) getSaoBernardoHoliday(year int) Holiday {

	return makeHoliday("São Bernardo", parseRuleDate(fmt.Sprint(year, "-08-20")), Regional, c.region)
}
func (c portugalRules) getSaoBartolomeuHoliday(year int) Holiday {

	return makeHoliday("São Bartolomeu", parseRuleDate(fmt.Sprint(year, "-08-24")), Regional, c.region)
}
func (c portugalRules) getNossaSenhoraDaLuzHoliday(year int) Holiday {

	return makeHoliday("Nossa Senhora da Luz", parseRuleDate(fmt.Sprint(year, "-09-08")), Regional, c.region)
}
func (c portugalRules) getSaoMateusHoliday(year int) Holiday {

	return makeHoliday("São Mateus", parseRuleDate(fmt.Sprint(year, "-09-21")), Regional, c.region)
}
func (c portugalRules) getSaoMiguelArcanjoHoliday(year int) Holiday {

	return makeHoliday("São Miguel Arcanjo", parseRuleDate(fmt.Sprint(year, "-09-29")), Regional, c.region)
}
func (c portugalRules) getSaoMartinhoHoliday(year int) Holiday {

	return makeHoliday("São Martinho", parseRuleDate(fmt.Sprint(year, "-11-11")), Regional, c.region)
}
func (c portugalRules) getAveiroRegions() []string {

	return []string{"PT-0101",
		"PT-0102",
		"PT-0103",
		"PT-0104",
		"PT-0105",
		"PT-0106",
		"PT-0107",
		"PT-0108",
		"PT-0109",
		"PT-0110",
		"PT-0111",
		"PT-0112",
		"PT-0113",
		"PT-0114",
		"PT-0115",
		"PT-0116",
		"PT-0117",
		"PT-0118",
		"PT-0119"}
}
func (c portugalRules) getAveiroHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-0101":
			return []Holiday{makeHoliday("Feriado Municipal de Águeda", c.getEasterBasedDate(year, 50), Regional, c.region)}
		case "PT-0102":
			return []Holiday{makeHoliday("Segunda-feira da Senhora do Socorro", (parseRuleDate(fmt.Sprint("third sunday of august ", year))).addDay(), Regional, c.region)}
		case "PT-0103":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-0104":
			return []Holiday{makeHoliday("Rainha Santa Mafalda", parseRuleDate(fmt.Sprint(year, "-05-02")), Regional, c.region)}
		case "PT-0105":
			return []Holiday{makeHoliday("Santa Joana Princesa", parseRuleDate(fmt.Sprint(year, "-05-12")), Regional, c.region)}
		case "PT-0106":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-0107":
			return []Holiday{makeHoliday("Dia da Cidade de Espinho", parseRuleDate(fmt.Sprint(year, "-06-16")), Regional, c.region)}
		case "PT-0108":
			return []Holiday{c.getSantoAntonioHoliday(year)}
		case "PT-0110":
			return []Holiday{c.getSegundaFeiraDePascoaHoliday(year)}
		case "PT-0111":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-0112":
			return []Holiday{makeHoliday("Nossa Senhora da Natividade", parseRuleDate(fmt.Sprint(year, "-09-08")), Regional, c.region)}
		case "PT-0113":
			return []Holiday{makeHoliday("Nossa Senhora de La Salette", (parseRuleDate(fmt.Sprint("second sunday of august ", year))).addDay(), Regional, c.region)}
		case "PT-0114":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-0115":
			return []Holiday{makeHoliday("São Cristóvão", parseRuleDate(fmt.Sprint(year, "-07-25")), Regional, c.region)}
		case "PT-0109":
			return []Holiday{makeHoliday("São Sebastião", parseRuleDate(fmt.Sprint(year, "-01-20")), Regional, c.region)}
		case "PT-0116":
			return []Holiday{makeHoliday("Elevação a cidade e fundação do município", parseRuleDate(fmt.Sprint(year, "-10-11")), Regional, c.region)}
		case "PT-0117":
			return []Holiday{c.getSaoMateusHoliday(year)}
		case "PT-0118":
			return []Holiday{makeHoliday("Dia do Município e Nossa Senhora de Vagos", c.getEasterBasedDate(year, 50), Regional, c.region)}
		case "PT-0119":
			return []Holiday{c.getSantoAntonioHoliday(year)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getBejaRegions() []string {

	return []string{"PT-0201",
		"PT-0202",
		"PT-0203",
		"PT-0204",
		"PT-0205",
		"PT-0206",
		"PT-0207",
		"PT-0208",
		"PT-0209",
		"PT-0210",
		"PT-0211",
		"PT-0212",
		"PT-0213",
		"PT-0214"}
}
func (c portugalRules) getBejaHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-0201":
			return []Holiday{c.getSantoAntonioHoliday(year)}
		case "PT-0202":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-0203":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-0204":
			return []Holiday{makeHoliday("Festa de Nossa Senhora da Conceição", parseRuleDate(fmt.Sprint(year, "-08-28")), Regional, c.region)}
		case "PT-0205":
			return []Holiday{makeHoliday("Dia da Espiga", c.getEasterBasedDate(year, 39), Regional, c.region)}
		case "PT-0206":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-0207":
			return []Holiday{c.getSegundaFeiraDePascoaHoliday(year)}
		case "PT-0208":
			return []Holiday{makeHoliday("Outorgação do foral manuelino", parseRuleDate(fmt.Sprint(year, "-03-05")), Regional, c.region)}
		case "PT-0209":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-0210":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-0211":
			return []Holiday{makeHoliday("Nossa Senhora da Piedade", parseRuleDate(fmt.Sprint(year, "-09-08")), Regional, c.region)}
		case "PT-0212":
			return []Holiday{makeHoliday("Nossa Senhora da Cola", parseRuleDate(fmt.Sprint(year, "-09-08")), Regional, c.region)}
		case "PT-0213":
			return []Holiday{makeHoliday("Nossa Senhora de Guadalupe", c.getEasterBasedDate(year, 2), Regional, c.region)}
		case "PT-0214":
			return []Holiday{makeHoliday("Dia da Espiga", c.getEasterBasedDate(year, 39), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getBragaRegions() []string {

	return []string{"PT-0301",
		"PT-0302",
		"PT-0303",
		"PT-0304",
		"PT-0305",
		"PT-0306",
		"PT-0307",
		"PT-0308",
		"PT-0309",
		"PT-0310",
		"PT-0311",
		"PT-0312",
		"PT-0313",
		"PT-0314"}
}
func (c portugalRules) getBragaHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-0301":
			return []Holiday{c.getSantoAntonioHoliday(year)}
		case "PT-0302":
			return []Holiday{makeHoliday("Santa Cruz", parseRuleDate(fmt.Sprint(year, "-05-03")), Regional, c.region)}
		case "PT-0303":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-0304":
			return []Holiday{c.getSaoMiguelArcanjoHoliday(year)}
		case "PT-0305":
			return []Holiday{c.getSaoTiagoHoliday(year)}
		case "PT-0306":
			return []Holiday{makeHoliday("Elevação a vila", parseRuleDate(fmt.Sprint(year, "-08-19")), Regional, c.region)}
		case "PT-0307":
			return []Holiday{makeHoliday("Feiras Francas", parseRuleDate(fmt.Sprint(year, "-05-16")), Regional, c.region)}
		case "PT-0308":
			return []Holiday{makeHoliday("Batalha de São Mamede", parseRuleDate(fmt.Sprint(year, "-06-24")), Regional, c.region)}
		case "PT-0309":
			return []Holiday{c.getSaoJoseHoliday(year)}
		case "PT-0310":
			return []Holiday{makeHoliday("Foral de D. Manuel I", parseRuleDate(fmt.Sprint(year, "-10-20")), Regional, c.region)}
		case "PT-0311":
			return []Holiday{makeHoliday("Feira da Ladra", (parseRuleDate(fmt.Sprint("first saturday of october ", year))).addDays(2), Regional, c.region)}
		case "PT-0312":
			return []Holiday{c.getSantoAntonioHoliday(year)}
		case "PT-0313":
			return []Holiday{c.getSantoAntonioHoliday(year)}
		case "PT-0314":
			return []Holiday{makeHoliday("Restauração do município", parseRuleDate(fmt.Sprint(year, "-03-19")), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getBragancaRegions() []string {

	return []string{"PT-0401",
		"PT-0402",
		"PT-0403",
		"PT-0404",
		"PT-0405",
		"PT-0406",
		"PT-0407",
		"PT-0408",
		"PT-0409",
		"PT-0410",
		"PT-0411",
		"PT-0412"}
}
func (c portugalRules) getBragancaHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-0401":
			return []Holiday{makeHoliday("Foral de D. Dinis", parseRuleDate(fmt.Sprint(year, "-05-08")), Regional, c.region)}
		case "PT-0402":
			return []Holiday{makeHoliday("Nossa Senhora das Graças", parseRuleDate(fmt.Sprint(year, "-08-22")), Regional, c.region)}
		case "PT-0403":
			return []Holiday{makeHoliday("Feriado Municipal de Carrazeda de Ansiães", parseRuleDate(fmt.Sprint(year, "-08-31")), Regional, c.region)}
		case "PT-0404":
			return []Holiday{c.getSegundaFeiraDePascoaHoliday(year)}
		case "PT-0405":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-0406":
			return []Holiday{makeHoliday("Elevação a cidade", parseRuleDate(fmt.Sprint(year, "-07-10")), Regional, c.region)}
		case "PT-0407":
			return []Holiday{makeHoliday("Outorgação do Foral de D. Afonso III", parseRuleDate(fmt.Sprint(year, "-05-25")), Regional, c.region)}
		case "PT-0408":
			return []Holiday{makeHoliday("Feira dos Gorazes", parseRuleDate(fmt.Sprint(year, "-10-15")), Regional, c.region)}
		case "PT-0409":
			return []Holiday{c.getSaoJoseHoliday(year)}
		case "PT-0410":
			return []Holiday{c.getSaoBartolomeuHoliday(year)}
		case "PT-0411":
			return []Holiday{c.getSaoLourencoHoliday(year)}
		case "PT-0412":
			return []Holiday{makeHoliday("Outorgação do Foral Manuelino", parseRuleDate(fmt.Sprint(year, "-05-20")), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getCasteloBrancoRegions() []string {

	return []string{"PT-0501",
		"PT-0502",
		"PT-0503",
		"PT-0504",
		"PT-0505",
		"PT-0506",
		"PT-0507",
		"PT-0508",
		"PT-0509",
		"PT-0510",
		"PT-0511"}
}
func (c portugalRules) getCasteloBrancoHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-0501":
			return []Holiday{makeHoliday("Primeira missa no Brasil", parseRuleDate(fmt.Sprint(year, "-04-26")), Regional, c.region)}
		case "PT-0502":
			return []Holiday{makeHoliday("Nossa Senhora de Mércoles", c.getEasterBasedDate(year, 2), Regional, c.region)}
		case "PT-0503":
			return []Holiday{makeHoliday("Elevação a cidade", parseRuleDate(fmt.Sprint(year, "-10-20")), Regional, c.region)}
		case "PT-0504":
			return []Holiday{makeHoliday("Santa Luzia", parseRuleDate(fmt.Sprint(year, "-09-15")), Regional, c.region)}
		case "PT-0505":
			return []Holiday{makeHoliday("Nossa Senhora do Almortão", c.getEasterBasedDate(year, 15), Regional, c.region)}
		case "PT-0506":
			return []Holiday{makeHoliday("Santa Margarida", (parseRuleDate(fmt.Sprint("second sunday of august ", year))).addDay(), Regional, c.region)}
		case "PT-0507":
			return []Holiday{c.getSegundaFeiraDePascoaHoliday(year)}
		case "PT-0508":
			return []Holiday{c.getSantoAntonioHoliday(year)}
		case "PT-0509":
			return []Holiday{makeHoliday("São Nuno de Santa Maria", parseRuleDate(fmt.Sprint(year, "-06-24")), Regional, c.region)}
		case "PT-0510":
			return []Holiday{makeHoliday("Recebimento do Foral de D. Dinis", parseRuleDate(fmt.Sprint(year, "-09-19")), Regional, c.region)}
		case "PT-0511":
			return []Holiday{makeHoliday("Nossa Senhora da Alagada", (parseRuleDate(fmt.Sprint("fourth sunday of august ", year))).addDay(), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getCoimbraRegions() []string {

	return []string{"PT-0601",
		"PT-0602",
		"PT-0603",
		"PT-0604",
		"PT-0605",
		"PT-0606",
		"PT-0607",
		"PT-0608",
		"PT-0609",
		"PT-0610",
		"PT-0611",
		"PT-0612",
		"PT-0613",
		"PT-0614",
		"PT-0615",
		"PT-0616",
		"PT-0617"}
}
func (c portugalRules) getCoimbraHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-0601":
			return []Holiday{makeHoliday("Nossa Senhora do Mont'Alto", parseRuleDate(fmt.Sprint(year, "-09-07")), Regional, c.region)}
		case "PT-0602":
			return []Holiday{c.getSaoTiagoHoliday(year)}
		case "PT-0603":
			return []Holiday{makeHoliday("Rainha Santa Isabel", parseRuleDate(fmt.Sprint(year, "-07-04")), Regional, c.region)}
		case "PT-0604":
			return []Holiday{makeHoliday("Santa Cristina", parseRuleDate(fmt.Sprint(year, "-07-24")), Regional, c.region)}
		case "PT-0605":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-0606":
			return []Holiday{makeHoliday("Doação de Góis a Anaia Vestrares", parseRuleDate(fmt.Sprint(year, "-08-13")), Regional, c.region)}
		case "PT-0607":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-0608":
			return []Holiday{makeHoliday("São Tomé", parseRuleDate(fmt.Sprint(year, "-07-25")), Regional, c.region)}
		case "PT-0609":
			return []Holiday{makeHoliday("Nascimento de José Falcão", parseRuleDate(fmt.Sprint(year, "-06-01")), Regional, c.region)}
		case "PT-0610":
			return []Holiday{makeHoliday("Nossa Senhora da Vitória", parseRuleDate(fmt.Sprint(year, "-09-08")), Regional, c.region)}
		case "PT-0611":
			return []Holiday{makeHoliday("Recebimento da notícia da Implantação da República", parseRuleDate(fmt.Sprint(year, "-10-07")), Regional, c.region)}
		case "PT-0612":
			return []Holiday{makeHoliday("Restauração dos títulos de vila isenta", parseRuleDate(fmt.Sprint(year, "-04-10")), Regional, c.region)}
		case "PT-0613":
			return []Holiday{makeHoliday("Nascimento de António José de Almeida", parseRuleDate(fmt.Sprint(year, "-07-17")), Regional, c.region)}
		case "PT-0614":
			return []Holiday{c.getSaoMiguelArcanjoHoliday(year)}
		case "PT-0615":
			return []Holiday{c.getSaoMateusHoliday(year)}
		case "PT-0616":
			return []Holiday{makeHoliday("Restauração da Comarca", parseRuleDate(fmt.Sprint(year, "-04-10")), Regional, c.region)}
		case "PT-0617":
			return []Holiday{makeHoliday("Restauração do município", parseRuleDate(fmt.Sprint(year, "-01-13")), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getEvoraRegions() []string {

	return []string{"PT-0701",
		"PT-0702",
		"PT-0703",
		"PT-0704",
		"PT-0705",
		"PT-0706",
		"PT-0707",
		"PT-0708",
		"PT-0709",
		"PT-0710",
		"PT-0711",
		"PT-0712",
		"PT-0713",
		"PT-0714"}
}
func (c portugalRules) getEvoraHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-0701":
			return []Holiday{makeHoliday("Segunda-feira de Pascoela (Nossa Senhora da Boa Nova)", c.getEasterBasedDate(year, 8), Regional, c.region)}
		case "PT-0702":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-0703":
			return []Holiday{c.getSegundaFeiraDePascoaHoliday(year)}
		case "PT-0704":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-0705":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-0706":
			return []Holiday{makeHoliday("São João de Deus", parseRuleDate(fmt.Sprint(year, "-03-08")), Regional, c.region)}
		case "PT-0707":
			return []Holiday{c.getSegundaFeiraDePascoaHoliday(year)}
		case "PT-0708":
			return []Holiday{makeHoliday("Nossa Senhora das Candeias", parseRuleDate(fmt.Sprint(year, "-02-02")), Regional, c.region)}
		case "PT-0709":
			return []Holiday{c.getSegundaFeiraDePascoaHoliday(year)}
		case "PT-0710":
			return []Holiday{c.getSegundaFeiraDePascoaHoliday(year)}
		case "PT-0711":
			return []Holiday{c.getSantoAntonioHoliday(year)}
		case "PT-0712":
			return []Holiday{makeHoliday("Elevação a concelho", parseRuleDate(fmt.Sprint(year, "-09-07")), Regional, c.region)}
		case "PT-0713":
			return []Holiday{makeHoliday("Restauração do concelho", parseRuleDate(fmt.Sprint(year, "-01-13")), Regional, c.region)}
		case "PT-0714":
			return []Holiday{makeHoliday("Nascimento de Couto Jardim", parseRuleDate(fmt.Sprint(year, "-08-16")), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getFaroRegions() []string {

	return []string{"PT-0801",
		"PT-0802",
		"PT-0803",
		"PT-0804",
		"PT-0805",
		"PT-0806",
		"PT-0807",
		"PT-0808",
		"PT-0809",
		"PT-0810",
		"PT-0811",
		"PT-0812",
		"PT-0813",
		"PT-0814",
		"PT-0815",
		"PT-0816"}
}
func (c portugalRules) getFaroHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-0801":
			return []Holiday{makeHoliday("Foral de D. Manuel I", parseRuleDate(fmt.Sprint(year, "-08-20")), Regional, c.region)}
		case "PT-0802":
			return []Holiday{makeHoliday("Festas de Alcoutim", parseRuleDate(fmt.Sprint("second friday of september ", year)), Regional, c.region)}
		case "PT-0803":
			return []Holiday{makeHoliday("Banho Santo", parseRuleDate(fmt.Sprint(year, "-08-29")), Regional, c.region)}
		case "PT-0804":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-0805":
			return []Holiday{makeHoliday("Elevação a cidade", parseRuleDate(fmt.Sprint(year, "-09-07")), Regional, c.region)}
		case "PT-0806":
			return []Holiday{c.getNossaSenhoraDaLuzHoliday(year)}
		case "PT-0807":
			return []Holiday{makeHoliday("São Gonçalo de Lagos", parseRuleDate(fmt.Sprint(year, "-10-27")), Regional, c.region)}
		case "PT-0808":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-0809":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-0810":
			return []Holiday{makeHoliday("Revolta de Olhão contra os Franceses", parseRuleDate(fmt.Sprint(year, "-06-16")), Regional, c.region)}
		case "PT-0811":
			return []Holiday{makeHoliday("Elevação a cidade", parseRuleDate(fmt.Sprint(year, "-12-11")), Regional, c.region)}
		case "PT-0812":
			return []Holiday{makeHoliday("Elevação a município", parseRuleDate(fmt.Sprint(year, "-06-01")), Regional, c.region)}
		case "PT-0813":
			return []Holiday{makeHoliday("Conquista da cidade aos Mouros", parseRuleDate(fmt.Sprint(year, "-09-03")), Regional, c.region)}
		case "PT-0814":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-0815":
			return []Holiday{c.getSaoVicenteHoliday(year)}
		case "PT-0816":
			return []Holiday{makeHoliday("Elevação a cidade", parseRuleDate(fmt.Sprint(year, "-05-13")), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getGuardaRegions() []string {

	return []string{"PT-0901",
		"PT-0902",
		"PT-0903",
		"PT-0904",
		"PT-0905",
		"PT-0906",
		"PT-0907",
		"PT-0908",
		"PT-0909",
		"PT-0910",
		"PT-0911",
		"PT-0912",
		"PT-0913",
		"PT-0914"}
}
func (c portugalRules) getGuardaHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-0901":
			return []Holiday{makeHoliday("Restauração do concelho", parseRuleDate(fmt.Sprint(year, "-02-10")), Regional, c.region)}
		case "PT-0902":
			return []Holiday{makeHoliday("Batalha do Côa", parseRuleDate(fmt.Sprint(year, "-07-02")), Regional, c.region)}
		case "PT-0903":
			return []Holiday{makeHoliday("Nascimento de Sacadura Cabral", parseRuleDate(fmt.Sprint(year, "-05-23")), Regional, c.region)}
		case "PT-0904":
			return []Holiday{makeHoliday("Batalha de Salgadela", parseRuleDate(fmt.Sprint(year, "-07-07")), Regional, c.region)}
		case "PT-0905":
			return []Holiday{c.getSaoMiguelArcanjoHoliday(year)}
		case "PT-0906":
			return []Holiday{makeHoliday("Nosso Senhor do Calvário", (parseRuleDate(fmt.Sprint("second sunday of august ", year))).addDay(), Regional, c.region)}
		case "PT-0907":
			return []Holiday{makeHoliday("Foral de D. Sancho I", parseRuleDate(fmt.Sprint(year, "-11-27")), Regional, c.region)}
		case "PT-0908":
			return []Holiday{makeHoliday("Outorgação do Foral", parseRuleDate(fmt.Sprint(year, "-03-04")), Regional, c.region)}
		case "PT-0909":
			return []Holiday{c.getSaoMartinhoHoliday(year)}
		case "PT-0910":
			return []Holiday{makeHoliday("Elevação a cidade", parseRuleDate(fmt.Sprint(year, "-08-25")), Regional, c.region)}
		case "PT-0911":
			return []Holiday{makeHoliday("Segunda-feira de Pascoela (Nossa Senhora dos Prazeres / Nossa Senhora da Graça)", c.getEasterBasedDate(year, 8), Regional, c.region)}
		case "PT-0912":
			return []Holiday{makeHoliday("Elevação a cidade", parseRuleDate(fmt.Sprint(year, "-07-03")), Regional, c.region)}
		case "PT-0913":
			return []Holiday{makeHoliday("Batalha de São Marcos", parseRuleDate(fmt.Sprint(year, "-05-29")), Regional, c.region)}
		case "PT-0914":
			return []Holiday{makeHoliday("Outorgação do foral de D. Dinis", parseRuleDate(fmt.Sprint(year, "-05-21")), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getLeiriaRegions() []string {

	return []string{"PT-1001",
		"PT-1002",
		"PT-1003",
		"PT-1004",
		"PT-1005",
		"PT-1006",
		"PT-1007",
		"PT-1008",
		"PT-1009",
		"PT-1010",
		"PT-1011",
		"PT-1012",
		"PT-1013",
		"PT-1014",
		"PT-1015",
		"PT-1016"}
}
func (c portugalRules) getLeiriaHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-1001":
			return []Holiday{c.getSaoBernardoHoliday(year)}
		case "PT-1002":
			return []Holiday{c.getSantoAntonioHoliday(year)}
		case "PT-1003":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1004":
			return []Holiday{makeHoliday("Batalha de Aljubarrota", parseRuleDate(fmt.Sprint(year, "-08-14")), Regional, c.region)}
		case "PT-1005":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-1006":
			return []Holiday{makeHoliday("Fundação da localidade pela rainha D. Leonor", parseRuleDate(fmt.Sprint(year, "-05-15")), Regional, c.region)}
		case "PT-1007":
			return []Holiday{makeHoliday("Fundação do município", parseRuleDate(fmt.Sprint(year, "-07-04")), Regional, c.region)}
		case "PT-1008":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1009":
			return []Holiday{makeHoliday("Elevação a cidade e fundação da diocese", parseRuleDate(fmt.Sprint(year, "-05-22")), Regional, c.region)}
		case "PT-1010":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1011":
			return []Holiday{makeHoliday("Nossa Senhora das Areias (ou da Nazaré)", parseRuleDate(fmt.Sprint(year, "-09-08")), Regional, c.region)}
		case "PT-1012":
			return []Holiday{makeHoliday("Tomada de Óbidos aos Mouros", parseRuleDate(fmt.Sprint(year, "-01-11")), Regional, c.region)}
		case "PT-1013":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-07-24")), Regional, c.region)}
		case "PT-1014":
			return []Holiday{makeHoliday("Nossa Senhora da Boa Viagem", (parseRuleDate(fmt.Sprint("first sunday of august ", year))).addDay(), Regional, c.region)}
		case "PT-1015":
			return []Holiday{c.getSaoMartinhoHoliday(year)}
		case "PT-1016":
			return []Holiday{c.getSaoPedroHoliday(year)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getLisboaRegions() []string {

	return []string{"PT-1101",
		"PT-1102",
		"PT-1103",
		"PT-1104",
		"PT-1105",
		"PT-1106",
		"PT-1107",
		"PT-1108",
		"PT-1109",
		"PT-1110",
		"PT-1111",
		"PT-1112",
		"PT-1113",
		"PT-1114",
		"PT-1115",
		"PT-1116"}
}
func (c portugalRules) getLisboaHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-1101":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1115":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-09-11")), Regional, c.region)}
		case "PT-1102":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1103":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1104":
			return []Holiday{makeHoliday("Restauração do município", parseRuleDate(fmt.Sprint(year, "-01-13")), Regional, c.region)}
		case "PT-1105":
			return []Holiday{c.getSantoAntonioHoliday(year)}
		case "PT-1106":
			return []Holiday{c.getSantoAntonioHoliday(year)}
		case "PT-1107":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-07-26")), Regional, c.region)}
		case "PT-1108":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1109":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1116":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-11-19")), Regional, c.region)}
		case "PT-1110":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-06-07")), Regional, c.region)}
		case "PT-1111":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-1112":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1113":
			return []Holiday{c.getSaoMartinhoHoliday(year)}
		case "PT-1114":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getPortalegreRegions() []string {

	return []string{"PT-1201",
		"PT-1202",
		"PT-1203",
		"PT-1204",
		"PT-1205",
		"PT-1206",
		"PT-1207",
		"PT-1208",
		"PT-1209",
		"PT-1210",
		"PT-1211",
		"PT-1212",
		"PT-1213",
		"PT-1214",
		"PT-1215"}
}
func (c portugalRules) getPortalegreHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-1201":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1202":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1203":
			return []Holiday{c.getSegundaFeiraDePascoaHoliday(year)}
		case "PT-1204":
			return []Holiday{c.getSegundaFeiraDePascoaHoliday(year)}
		case "PT-1205":
			return []Holiday{makeHoliday("Nossa Senhora da Luz", c.getEasterBasedDate(year, 1), Regional, c.region)}
		case "PT-1206":
			return []Holiday{makeHoliday("São Gregório", c.getEasterBasedDate(year, 1), Regional, c.region)}
		case "PT-1207":
			return []Holiday{makeHoliday("Batalha das Linhas de Elvas", parseRuleDate(fmt.Sprint(year, "-01-14")), Regional, c.region)}
		case "PT-1208":
			return []Holiday{makeHoliday("Batalha dos Atoleiros", parseRuleDate(fmt.Sprint(year, "-04-06")), Regional, c.region)}
		case "PT-1209":
			return []Holiday{makeHoliday("Recebimento do Foral Manuelino", parseRuleDate(fmt.Sprint(year, "-11-23")), Regional, c.region)}
		case "PT-1210":
			return []Holiday{makeHoliday("Nossa Senhora da Estrela", parseRuleDate(fmt.Sprint(year, "-09-08")), Regional, c.region)}
		case "PT-1211":
			return []Holiday{makeHoliday("Segunda-feira de Pascoela (Nossa Senhora dos Prazeres)", c.getEasterBasedDate(year, 8), Regional, c.region)}
		case "PT-1212":
			return []Holiday{makeHoliday("Nossa Senhora da Graça", c.getEasterBasedDate(year, 1), Regional, c.region)}
		case "PT-1213":
			return []Holiday{makeHoliday("Festa da Salgueirinha", c.getEasterBasedDate(year, 1), Regional, c.region)}
		case "PT-1214":
			return []Holiday{makeHoliday("Elevação a cidade e fundação da diocese", parseRuleDate(fmt.Sprint(year, "-05-23")), Regional, c.region)}
		case "PT-1215":
			return []Holiday{makeHoliday("Nossa Senhora do Carmo da Serra (de São Miguel)", c.getEasterBasedDate(year, 1), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getPortoRegions() []string {

	return []string{"PT-1301",
		"PT-1302",
		"PT-1303",
		"PT-1304",
		"PT-1305",
		"PT-1306",
		"PT-1307",
		"PT-1308",
		"PT-1309",
		"PT-1310",
		"PT-1311",
		"PT-1312",
		"PT-1313",
		"PT-1314",
		"PT-1315",
		"PT-1316",
		"PT-1317",
		"PT-1318"}
}
func (c portugalRules) getPortoHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-1301":
			return []Holiday{makeHoliday("Elevação a cidade", parseRuleDate(fmt.Sprint(year, "-07-08")), Regional, c.region)}
		case "PT-1302":
			return []Holiday{c.getSaoBartolomeuHoliday(year)}
		case "PT-1303":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-1304":
			return []Holiday{makeHoliday("Nossa Senhora do Rosário", (parseRuleDate(fmt.Sprint("first sunday of october ", year))).addDay(), Regional, c.region)}
		case "PT-1305":
			return []Holiday{makeHoliday("Nosso Senhor dos Aflitos", (parseRuleDate(fmt.Sprint("last sunday of july ", year))).addDay(), Regional, c.region)}
		case "PT-1306":
			return []Holiday{makeHoliday("Nossa Senhora do Bom Despacho", (parseRuleDate(fmt.Sprint("second sunday of july ", year))).addDay(), Regional, c.region)}
		case "PT-1307":
			return []Holiday{makeHoliday("Nossa Senhora da Natividade do Castelinho", parseRuleDate(fmt.Sprint(year, "-09-08")), Regional, c.region)}
		case "PT-1308":
			return []Holiday{makeHoliday("Terça-feira de Pentecostes", c.getEasterBasedDate(year, 51), Regional, c.region)}
		case "PT-1309":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-11-06")), Regional, c.region)}
		case "PT-1310":
			return []Holiday{makeHoliday("Divino Salvador", (parseRuleDate(fmt.Sprint("third sunday of july ", year))).addDay(), Regional, c.region)}
		case "PT-1311":
			return []Holiday{c.getSaoMartinhoHoliday(year)}
		case "PT-1312":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1313":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-1314":
			return []Holiday{c.getSaoBentoHoliday(year)}
		case "PT-1315":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1316":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1317":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1318":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-11-19")), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getSantaremRegions() []string {

	return []string{"PT-1401",
		"PT-1402",
		"PT-1403",
		"PT-1404",
		"PT-1405",
		"PT-1406",
		"PT-1407",
		"PT-1408",
		"PT-1409",
		"PT-1410",
		"PT-1411",
		"PT-1412",
		"PT-1413",
		"PT-1414",
		"PT-1415",
		"PT-1416",
		"PT-1417",
		"PT-1418",
		"PT-1419",
		"PT-1420",
		"PT-1421"}
}
func (c portugalRules) getSantaremHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-1401":
			return []Holiday{makeHoliday("Elevação a cidade", parseRuleDate(fmt.Sprint(year, "-06-14")), Regional, c.region)}
		case "PT-1402":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1403":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1404":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-04-02")), Regional, c.region)}
		case "PT-1405":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1406":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1407":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1408":
			return []Holiday{makeHoliday("Nossa Senhora da Boa Viagem", c.getEasterBasedDate(year, 1), Regional, c.region)}
		case "PT-1409":
			return []Holiday{makeHoliday("Dia do Campino do Sorraia", parseRuleDate(fmt.Sprint(year, "-08-17")), Regional, c.region)}
		case "PT-1410":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-11-24")), Regional, c.region)}
		case "PT-1411":
			return []Holiday{c.getSantoAntonioHoliday(year)}
		case "PT-1412":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1413":
			return []Holiday{c.getSegundaFeiraDePascoaHoliday(year)}
		case "PT-1414":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-11-06")), Regional, c.region)}
		case "PT-1415":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1416":
			return []Holiday{c.getSaoJoseHoliday(year)}
		case "PT-1417":
			return []Holiday{makeHoliday("Elevação à categoria de vila", parseRuleDate(fmt.Sprint(year, "-09-22")), Regional, c.region)}
		case "PT-1418":
			return []Holiday{makeHoliday("Fundação do Castelo Templário", parseRuleDate(fmt.Sprint(year, "-03-01")), Regional, c.region)}
		case "PT-1419":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1420":
			return []Holiday{c.getSantoAntonioHoliday(year)}
		case "PT-1421":
			return []Holiday{makeHoliday("Elevação a cidade", parseRuleDate(fmt.Sprint(year, "-06-20")), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getSetubalRegions() []string {

	return []string{"PT-1501",
		"PT-1502",
		"PT-1503",
		"PT-1504",
		"PT-1505",
		"PT-1506",
		"PT-1507",
		"PT-1508",
		"PT-1509",
		"PT-1510",
		"PT-1511",
		"PT-1512",
		"PT-1513"}
}
func (c portugalRules) getSetubalHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-1501":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1502":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1503":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1504":
			return []Holiday{makeHoliday("Elevação a cidade", parseRuleDate(fmt.Sprint(year, "-06-28")), Regional, c.region)}
		case "PT-1505":
			return []Holiday{makeHoliday("Criação do município através do foral", parseRuleDate(fmt.Sprint(year, "-10-22")), Regional, c.region)}
		case "PT-1506":
			return []Holiday{makeHoliday("Festas em Honra de Nossa Senhora da Boa Viagem", (parseRuleDate(fmt.Sprint("second sunday of september ", year))).addDays(2), Regional, c.region)}
		case "PT-1507":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-1508":
			return []Holiday{makeHoliday("Atribuição do Foral Manuelino", parseRuleDate(fmt.Sprint(year, "-06-01")), Regional, c.region)}
		case "PT-1509":
			return []Holiday{c.getSaoTiagoHoliday(year)}
		case "PT-1510":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-1511":
			return []Holiday{makeHoliday("Nosso Senhor Jesus das Chagas", parseRuleDate(fmt.Sprint(year, "-05-04")), Regional, c.region)}
		case "PT-1512":
			return []Holiday{makeHoliday("Nascimento de Bocage", parseRuleDate(fmt.Sprint(year, "-09-15")), Regional, c.region)}
		case "PT-1513":
			return []Holiday{makeHoliday("Elevação a vila", parseRuleDate(fmt.Sprint(year, "-11-24")), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getVianaDoCasteloRegions() []string {

	return []string{"PT-1601",
		"PT-1602",
		"PT-1603",
		"PT-1604",
		"PT-1605",
		"PT-1606",
		"PT-1607",
		"PT-1608",
		"PT-1609",
		"PT-1610"}
}
func (c portugalRules) getVianaDoCasteloHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-1601":
			return []Holiday{c.getSaoBentoHoliday(year)}
		case "PT-1602":
			return []Holiday{c.getSegundaFeiraDePascoaHoliday(year)}
		case "PT-1603":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1604":
			return []Holiday{makeHoliday("Outorgação do Foral", parseRuleDate(fmt.Sprint(year, "-03-12")), Regional, c.region)}
		case "PT-1605":
			return []Holiday{c.getSaoLourencoHoliday(year)}
		case "PT-1606":
			return []Holiday{c.getSaoBartolomeuHoliday(year)}
		case "PT-1607":
			return []Holiday{func() Holiday {
				if year >= 2025 {
					return makeHoliday("Outorgação do Foral a vila por D. Teresa", parseRuleDate(fmt.Sprint(year, "-03-04")), Regional, c.region)
				}
				return makeHoliday("Nossa Senhora das Dores", (parseRuleDate(fmt.Sprint("second sunday of september ", year))).addDays(2), Regional, c.region)
			}()}
		case "PT-1608":
			return []Holiday{makeHoliday("São Teotónio", parseRuleDate(fmt.Sprint(year, "-02-18")), Regional, c.region)}
		case "PT-1609":
			return []Holiday{makeHoliday("Nossa Senhora da Agonia", parseRuleDate(fmt.Sprint(year, "-08-20")), Regional, c.region)}
		case "PT-1610":
			return []Holiday{makeHoliday("Dia do Município, dos Bombeiros Voluntários e da Proteção Civil", parseRuleDate(fmt.Sprint(year, "-10-01")), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getVilaRealRegions() []string {

	return []string{"PT-1701",
		"PT-1702",
		"PT-1703",
		"PT-1704",
		"PT-1705",
		"PT-1706",
		"PT-1707",
		"PT-1708",
		"PT-1709",
		"PT-1710",
		"PT-1711",
		"PT-1712",
		"PT-1713",
		"PT-1714"}
}
func (c portugalRules) getVilaRealHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-1701":
			return []Holiday{c.getSaoMartinhoHoliday(year)}
		case "PT-1702":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-11-06")), Regional, c.region)}
		case "PT-1703":
			return []Holiday{makeHoliday("Batalha de Chaves", parseRuleDate(fmt.Sprint(year, "-07-08")), Regional, c.region)}
		case "PT-1704":
			return []Holiday{makeHoliday("Santo André", parseRuleDate(fmt.Sprint(year, "-11-30")), Regional, c.region)}
		case "PT-1705":
			return []Holiday{c.getSaoTiagoHoliday(year)}
		case "PT-1706":
			return []Holiday{makeHoliday("Atribuição do foral", parseRuleDate(fmt.Sprint(year, "-06-09")), Regional, c.region)}
		case "PT-1707":
			return []Holiday{makeHoliday("Fundação do município", parseRuleDate(fmt.Sprint(year, "-05-08")), Regional, c.region)}
		case "PT-1708":
			return []Holiday{c.getNossaSenhoraDoSocorroHoliday(year)}
		case "PT-1709":
			return []Holiday{c.getNossaSenhoraDoSocorroHoliday(year)}
		case "PT-1710":
			return []Holiday{makeHoliday("Nossa Senhora do Rosário", parseRuleDate(fmt.Sprint(year, "-09-08")), Regional, c.region)}
		case "PT-1711":
			return []Holiday{makeHoliday("Santa Marta", parseRuleDate(fmt.Sprint(year, "-07-29")), Regional, c.region)}
		case "PT-1712":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-11-06")), Regional, c.region)}
		case "PT-1713":
			return []Holiday{makeHoliday("Atribuição do Foral Manuelino", parseRuleDate(fmt.Sprint(year, "-05-16")), Regional, c.region)}
		case "PT-1714":
			return []Holiday{c.getSantoAntonioHoliday(year)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getViseuRegions() []string {

	return []string{"PT-1801",
		"PT-1802",
		"PT-1803",
		"PT-1804",
		"PT-1805",
		"PT-1806",
		"PT-1807",
		"PT-1808",
		"PT-1809",
		"PT-1810",
		"PT-1811",
		"PT-1812",
		"PT-1813",
		"PT-1814",
		"PT-1815",
		"PT-1816",
		"PT-1817",
		"PT-1818",
		"PT-1819",
		"PT-1820",
		"PT-1821",
		"PT-1822",
		"PT-1823",
		"PT-1824"}
}
func (c portugalRules) getViseuHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-1801":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1802":
			return []Holiday{makeHoliday("Nossa Senhora das Febres", (parseRuleDate(fmt.Sprint("third sunday of july ", year))).addDay(), Regional, c.region)}
		case "PT-1803":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-1804":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1805":
			return []Holiday{makeHoliday("Nossa Senhora dos Remédios", parseRuleDate(fmt.Sprint(year, "-09-08")), Regional, c.region)}
		case "PT-1806":
			return []Holiday{makeHoliday("Nossa Senhora do Castelo", parseRuleDate(fmt.Sprint(year, "-09-08")), Regional, c.region)}
		case "PT-1807":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1808":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1809":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1810":
			return []Holiday{makeHoliday("Restauração do município", parseRuleDate(fmt.Sprint(year, "-10-07")), Regional, c.region)}
		case "PT-1811":
			return []Holiday{makeHoliday("São Genésio", parseRuleDate(fmt.Sprint(year, "-08-25")), Regional, c.region)}
		case "PT-1812":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-1813":
			return []Holiday{c.getSaoMiguelArcanjoHoliday(year)}
		case "PT-1814":
			return []Holiday{c.getQuintaFeiraDaAscensaoHoliday(year)}
		case "PT-1815":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1816":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-1817":
			return []Holiday{c.getSaoBernardoHoliday(year)}
		case "PT-1818":
			return []Holiday{makeHoliday("Festa de Nossa Senhora ao Pé da Cruz", parseRuleDate(fmt.Sprint(year, "-05-03")), Regional, c.region)}
		case "PT-1819":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-1820":
			return []Holiday{c.getSaoMiguelArcanjoHoliday(year)}
		case "PT-1821":
			return []Holiday{makeHoliday("Santa Eufémia", parseRuleDate(fmt.Sprint(year, "-09-16")), Regional, c.region)}
		case "PT-1822":
			return []Holiday{makeHoliday("Estabelecimento e denominação da sede de concelho", parseRuleDate(fmt.Sprint(year, "-03-02")), Regional, c.region)}
		case "PT-1823":
			return []Holiday{c.getSaoMateusHoliday(year)}
		case "PT-1824":
			return []Holiday{makeHoliday("São Frei Gil", parseRuleDate(fmt.Sprint(year, "-05-14")), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getMadeiraRegions() []string {

	return []string{"PT-3101",
		"PT-3102",
		"PT-3103",
		"PT-3104",
		"PT-3105",
		"PT-3106",
		"PT-3107",
		"PT-3108",
		"PT-3109",
		"PT-3110",
		"PT-3201"}
}
func (c portugalRules) getMadeiraHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-3101":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-3102":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-10-04")), Regional, c.region)}
		case "PT-3103":
			return []Holiday{makeHoliday("Dia da Cidade do Funchal", parseRuleDate(fmt.Sprint(year, "-08-21")), Regional, c.region)}
		case "PT-3104":
			return []Holiday{makeHoliday("Criação da Capitania de Machico", parseRuleDate(fmt.Sprint(year, "-05-08")), Regional, c.region)}
		case "PT-3105":
			return []Holiday{c.getNossaSenhoraDaLuzHoliday(year)}
		case "PT-3106":
			return []Holiday{c.getSantaMariaMadalenaHoliday(year)}
		case "PT-3107":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-3108":
			return []Holiday{makeHoliday("Santo Amaro", parseRuleDate(fmt.Sprint(year, "-01-15")), Regional, c.region)}
		case "PT-3109":
			return []Holiday{makeHoliday("Fundação do município", parseRuleDate(fmt.Sprint(year, "-05-25")), Regional, c.region)}
		case "PT-3110":
			return []Holiday{c.getSaoVicenteHoliday(year)}
		case "PT-3201":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-06-24")), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
func (c portugalRules) getAcoresRegions() []string {

	return []string{"PT-4101",
		"PT-4201",
		"PT-4202",
		"PT-4203",
		"PT-4204",
		"PT-4205",
		"PT-4206",
		"PT-4301",
		"PT-4302",
		"PT-4401",
		"PT-4501",
		"PT-4502",
		"PT-4601",
		"PT-4602",
		"PT-4603",
		"PT-4701",
		"PT-4801",
		"PT-4802",
		"PT-4901"}
}
func (c portugalRules) getAcoresHolidays(year int) []Holiday {

	return func() []Holiday {
		switch c.region {
		case "PT-4101":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-4201":
			return []Holiday{makeHoliday("Criação do município", parseRuleDate(fmt.Sprint(year, "-04-11")), Regional, c.region)}
		case "PT-4202":
			return []Holiday{makeHoliday("Fundação do município", parseRuleDate(fmt.Sprint(year, "-07-18")), Regional, c.region)}
		case "PT-4203":
			return []Holiday{makeHoliday("Senhor Santo Cristo dos Milagres", c.getEasterBasedDate(year, 36), Regional, c.region)}
		case "PT-4204":
			return []Holiday{makeHoliday("Oitava do Corpo de Deus", c.getEasterBasedDate(year, 61), Regional, c.region)}
		case "PT-4205":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-4206":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-4301":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-4302":
			return []Holiday{makeHoliday("Batalha da Praia", parseRuleDate(fmt.Sprint(year, "-08-11")), Regional, c.region)}
		case "PT-4401":
			return []Holiday{makeHoliday("Senhor Santo Cristo dos Milagres", (parseRuleDate(fmt.Sprint("second sunday of august ", year))).addDay(), Regional, c.region)}
		case "PT-4501":
			return []Holiday{makeHoliday("Santa Catarina de Alexandria", parseRuleDate(fmt.Sprint(year, "-11-25")), Regional, c.region)}
		case "PT-4502":
			return []Holiday{makeHoliday("São Jorge", parseRuleDate(fmt.Sprint(year, "-04-23")), Regional, c.region)}
		case "PT-4601":
			return []Holiday{c.getSaoPedroHoliday(year)}
		case "PT-4602":
			return []Holiday{c.getSantaMariaMadalenaHoliday(year)}
		case "PT-4603":
			return []Holiday{makeHoliday("São Roque", parseRuleDate(fmt.Sprint(year, "-08-16")), Regional, c.region)}
		case "PT-4701":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-4801":
			return []Holiday{makeHoliday("Nossa Senhora do Rosário", (parseRuleDate(fmt.Sprint("third sunday of july ", year))).addDay(), Regional, c.region)}
		case "PT-4802":
			return []Holiday{c.getSaoJoaoHoliday(year)}
		case "PT-4901":
			return []Holiday{makeHoliday("Elevação a vila e sede de concelho", parseRuleDate(fmt.Sprint(year, "-06-20")), Regional, c.region)}
		default:
			return []Holiday{}
		}
	}()
}
