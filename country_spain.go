package holidays

import (
	"fmt"
)

type spainRules struct{ ruleContext }

func (c spainRules) allHolidays(year int) []Holiday {

	return concat([]Holiday{makeHoliday("Año Nuevo", parseRuleDate(fmt.Sprint(year, "-01-01")), National, ""),
		makeHoliday("Epifanía del Señor", parseRuleDate(fmt.Sprint(year, "-01-06")), National, ""),
		makeHoliday("Día del Trabajador", parseRuleDate(fmt.Sprint(year, "-05-01")), National, ""),
		makeHoliday("Asunción de la Virgen", parseRuleDate(fmt.Sprint(year, "-08-15")), National, ""),
		makeHoliday("Fiesta Nacional de España", parseRuleDate(fmt.Sprint(year, "-10-12")), National, ""),
		makeHoliday("Todos los Santos", parseRuleDate(fmt.Sprint(year, "-11-01")), National, ""),
		makeHoliday("Día de la Constitución Española", parseRuleDate(fmt.Sprint(year, "-12-06")), National, ""),
		makeHoliday("Inmaculada Concepción", parseRuleDate(fmt.Sprint(year, "-12-08")), National, ""),
		makeHoliday("Navidad", parseRuleDate(fmt.Sprint(year, "-12-25")), National, "")}, c.variableHolidays(year), c.regionHolidays(year))
}
func (c spainRules) variableHolidays(year int) []Holiday {
	var easter Date

	easter = c.easter(year)
	return []Holiday{makeHoliday("Viernes Santo", (easter).subDays(2), National, "")}
}
func (c spainRules) regionHolidays2022(year int) map[string]Date {
	var juevesSanto map[string]Date

	var lunesPascua map[string]Date

	var fiestaTrabajo map[string]Date

	var sanJuan map[string]Date

	var santiagoApostol map[string]Date

	var navidad map[string]Date

	juevesSanto = map[string]Date{"Jueves Santo": ruleDate(year, 4, 14)}
	lunesPascua = map[string]Date{"Lunes de Pascua": ruleDate(year, 4, 18)}
	fiestaTrabajo = map[string]Date{"Lunes siguiente a la Fiesta del Trabajo": ruleDate(year, 5, 2)}
	sanJuan = map[string]Date{"San Juan": ruleDate(year, 6, 24)}
	santiagoApostol = map[string]Date{"Santiago Apóstol": ruleDate(year, 7, 25)}
	navidad = map[string]Date{"Lunes siguiente a Navidad": ruleDate(year, 12, 26)}
	return func() map[string]Date {
		switch c.region {
		case "es-an":
			return union(union(union(map[string]Date{"Día de Andalucía": ruleDate(year, 2, 28)}, juevesSanto), fiestaTrabajo), navidad)
		case "es-ar":
			return union(union(union(map[string]Date{"Lunes siguiente a San Jorge, Día de Aragón": ruleDate(year, 4, 23)}, juevesSanto), fiestaTrabajo), navidad)
		case "es-as":
			return union(union(union(map[string]Date{"Día de Asturias": ruleDate(year, 9, 8)}, juevesSanto), fiestaTrabajo), navidad)
		case "es-cb":
			return union(union(map[string]Date{"Día de las Instituciones de Cantabria": ruleDate(year, 7, 28),
				"La Bien Aparecida": ruleDate(year, 9, 15)}, juevesSanto), navidad)
		case "es-ce":
			return union(map[string]Date{"Fiesta del Sacrificio Eid al-Adha": ruleDate(year, 7, 9),
				"Nuestra Señora de África": ruleDate(year, 8, 5),
				"Día de Ceuta":             ruleDate(year, 9, 2)}, juevesSanto)
		case "es-cl":
			return union(union(union(map[string]Date{"Día de Castilla y León": ruleDate(year, 4, 23)}, juevesSanto), fiestaTrabajo), navidad)
		case "es-cm":
			return union(union(map[string]Date{"Día de Castilla-La Mancha": ruleDate(year, 5, 31),
				"Corpus Christi": ruleDate(year, 6, 16)}, juevesSanto), navidad)
		case "es-cn":
			return union(union(map[string]Date{"Día de Canarias": ruleDate(year, 5, 30)}, juevesSanto), navidad)
		case "es-ct":
			return union(union(union(map[string]Date{"Pascua Granada": ruleDate(year, 6, 6)}, lunesPascua), sanJuan), navidad)
		case "es-ex":
			return union(union(union(map[string]Date{"Día de Extremadura": ruleDate(year, 9, 8)}, juevesSanto), fiestaTrabajo), navidad)
		case "es-ga":
			return union(union(map[string]Date{"Día de las Letras Gallegas": ruleDate(year, 5, 17),
				"Santiago Apóstol / Día de Galicia": ruleDate(year, 7, 25)}, juevesSanto), sanJuan)
		case "es-ib":
			return union(union(union(map[string]Date{"Día de les Illes Balears": ruleDate(year, 3, 1)}, juevesSanto), lunesPascua), navidad)
		case "es-mc":
			return union(union(union(map[string]Date{"Día de la Región de Murcia": ruleDate(year, 6, 9)}, juevesSanto), fiestaTrabajo), navidad)
		case "es-md":
			return union(union(union(map[string]Date{"Fiesta de la Comunidad de Madrid": ruleDate(year, 5, 2)}, juevesSanto), santiagoApostol), navidad)
		case "es-ml":
			return union(union(map[string]Date{"Fiesta del Eid al-Fitr": ruleDate(year, 5, 3),
				"Fiesta del Sacrificio Eid al-Adha": ruleDate(year, 7, 11)}, juevesSanto), navidad)
		case "es-nc":
			return union(union(union(juevesSanto, lunesPascua), santiagoApostol), navidad)
		case "es-pv":
			return union(union(union(map[string]Date{"V Centenario de la Primera Vuelta al Mundo": ruleDate(year, 9, 6)}, juevesSanto), lunesPascua), santiagoApostol)
		case "es-ri":
			return union(union(union(map[string]Date{"Día de La Rioja": ruleDate(year, 6, 9)}, juevesSanto), lunesPascua), navidad)
		case "es-vc":
			return union(union(union(map[string]Date{"Día de la Comunidad Valenciana": ruleDate(year, 10, 9),
				"San José": ruleDate(year, 3, 19)}, juevesSanto), lunesPascua), sanJuan)
		case "":
			return map[string]Date{}
		default:
			return func() map[string]Date { panic(ruleFailure{ErrUnsupportedYear}) }()
		}
	}()
}
func (c spainRules) regionHolidays2023(year int) map[string]Date {
	var anoNuevo map[string]Date

	var jueveSanto map[string]Date

	var lunesPascua map[string]Date

	var sanJuan map[string]Date

	var fiestaSacrificio map[string]Date

	var santiagoApostol map[string]Date

	anoNuevo = map[string]Date{"Lunes siguiente a la Fiesta de Año Nuevo": ruleDate(year, 1, 2)}
	jueveSanto = map[string]Date{"Jueves Santo": ruleDate(year, 4, 6)}
	lunesPascua = map[string]Date{"Lunes de Pascua": ruleDate(year, 4, 10)}
	sanJuan = map[string]Date{"San Juan": ruleDate(year, 6, 24)}
	fiestaSacrificio = map[string]Date{"Fiesta del Sacrificio Eid al-Adha": ruleDate(year, 6, 29)}
	santiagoApostol = map[string]Date{"Santiago Apóstol": ruleDate(year, 7, 25)}
	return func() map[string]Date {
		switch c.region {
		case "es-an":
			return union(union(map[string]Date{"Día de Andalucía": ruleDate(year, 2, 28)}, anoNuevo), jueveSanto)
		case "es-ar":
			return union(union(map[string]Date{"Lunes siguiente a San Jorge, Día de Aragón": ruleDate(year, 4, 24)}, anoNuevo), jueveSanto)
		case "es-as":
			return union(union(map[string]Date{"Día de Asturias": ruleDate(year, 9, 8)}, anoNuevo), jueveSanto)
		case "es-cb":
			return union(map[string]Date{"Día de las Instituciones de Cantabria": ruleDate(year, 7, 28),
				"La Bien Aparecida": ruleDate(year, 9, 15)}, jueveSanto)
		case "es-ce":
			return union(union(map[string]Date{"Nuestra Señora de África": ruleDate(year, 8, 5),
				"Día de Ceuta": ruleDate(year, 9, 2)}, jueveSanto), fiestaSacrificio)
		case "es-cl":
			return union(union(anoNuevo, jueveSanto), santiagoApostol)
		case "es-cm":
			return union(map[string]Date{"Día de Castilla-La Mancha": ruleDate(year, 5, 31),
				"Corpus Christi": ruleDate(year, 6, 8)}, jueveSanto)
		case "es-cn":
			return union(map[string]Date{"Día de Canarias": ruleDate(year, 5, 30)}, jueveSanto)
		case "es-ct":
			return union(union(map[string]Date{"Fiesta Nacional de Cataluña": ruleDate(year, 9, 11),
				"San Esteban": ruleDate(year, 12, 26)}, lunesPascua), sanJuan)
		case "es-ex":
			return union(map[string]Date{"Carnaval": ruleDate(year, 2, 13),
				"Día de Extremadura": ruleDate(year, 9, 8)}, jueveSanto)
		case "es-ga":
			return union(map[string]Date{"Día de las Letras Gallegas": ruleDate(year, 5, 17),
				"Santiago Apóstol / Día de Galicia": ruleDate(year, 7, 25)}, jueveSanto)
		case "es-ib":
			return union(map[string]Date{"Día de les Illes Balears": ruleDate(year, 3, 1)}, lunesPascua)
		case "es-mc":
			return union(union(map[string]Date{"Día de la Región de Murcia": ruleDate(year, 6, 9)}, anoNuevo), jueveSanto)
		case "es-md":
			return union(map[string]Date{"Lunes siguiente A San José": ruleDate(year, 3, 20),
				"Fiesta de la Comunidad de Madrid": ruleDate(year, 5, 2)}, jueveSanto)
		case "es-ml":
			return union(union(map[string]Date{"Fiesta del Eid al-Fitr": ruleDate(year, 4, 21)}, jueveSanto), fiestaSacrificio)
		case "es-nc":
			return union(union(jueveSanto, lunesPascua), santiagoApostol)
		case "es-pv":
			return union(union(jueveSanto, lunesPascua), santiagoApostol)
		case "es-ri":
			return union(union(map[string]Date{"Día de La Rioja": ruleDate(year, 6, 9)}, jueveSanto), lunesPascua)
		case "es-vc":
			return union(union(map[string]Date{"Día de la Comunidad Valenciana": ruleDate(year, 10, 9)}, lunesPascua), sanJuan)
		case "":
			return map[string]Date{}
		default:
			return func() map[string]Date { panic(ruleFailure{ErrUnsupportedYear}) }()
		}
	}()
}
func (c spainRules) regionHolidays2024(year int) map[string]Date {
	var sanJose map[string]Date

	var juevesSanto map[string]Date

	var lunesPascua map[string]Date

	var fiestaSacrificio map[string]Date

	var sanJuan map[string]Date

	var santiagoApostol map[string]Date

	var inmaculadaConcepcion map[string]Date

	sanJose = map[string]Date{"San José": ruleDate(year, 3, 19)}
	juevesSanto = map[string]Date{"Jueves Santo": ruleDate(year, 3, 28)}
	lunesPascua = map[string]Date{"Lunes de Pascua": ruleDate(year, 4, 1)}
	fiestaSacrificio = map[string]Date{"Fiesta del Sacrificio Eid al-Adha": ruleDate(year, 6, 17)}
	sanJuan = map[string]Date{"San Juan": ruleDate(year, 6, 24)}
	santiagoApostol = map[string]Date{"Santiago Apóstol": ruleDate(year, 7, 25)}
	inmaculadaConcepcion = map[string]Date{"Lunes siguiente a la Inmaculada Concepción": ruleDate(year, 12, 9)}
	return func() map[string]Date {
		switch c.region {
		case "es-an":
			return union(union(map[string]Date{"Día de Andalucía": ruleDate(year, 2, 28)}, juevesSanto), inmaculadaConcepcion)
		case "es-ar":
			return union(union(map[string]Date{"San Jorge / Día de Aragón": ruleDate(year, 4, 23)}, juevesSanto), inmaculadaConcepcion)
		case "es-as":
			return union(union(map[string]Date{"Lunes siguiente al Día de Asturias": ruleDate(year, 9, 9)}, juevesSanto), inmaculadaConcepcion)
		case "es-cb":
			return union(union(juevesSanto, lunesPascua), santiagoApostol)
		case "es-ce":
			return union(union(map[string]Date{"Nuestra Señora de África": ruleDate(year, 8, 5)}, juevesSanto), fiestaSacrificio)
		case "es-cl":
			return union(union(map[string]Date{"Fiesta de Castilla y León": ruleDate(year, 4, 23)}, juevesSanto), inmaculadaConcepcion)
		case "es-cm":
			return union(map[string]Date{"Corpus Christi": ruleDate(year, 5, 30),
				"Día de Castilla-La Mancha": ruleDate(year, 5, 31)}, juevesSanto)
		case "es-cn":
			return union(map[string]Date{"Día de Canarias": ruleDate(year, 5, 30)}, juevesSanto)
		case "es-ct":
			return union(union(map[string]Date{"Fiesta Nacional de Cataluña": ruleDate(year, 9, 11),
				"San Esteban": ruleDate(year, 12, 26)}, lunesPascua), sanJuan)
		case "es-ex":
			return union(union(map[string]Date{"Carnaval": ruleDate(year, 2, 13)}, juevesSanto), inmaculadaConcepcion)
		case "es-ga":
			return union(map[string]Date{"Día de las Letras Gallegas": ruleDate(year, 5, 17),
				"Santiago Apóstol / Día de Galicia": ruleDate(year, 7, 25)}, juevesSanto)
		case "es-ib":
			return union(union(map[string]Date{"Día de les Illes Balears": ruleDate(year, 3, 1)}, juevesSanto), lunesPascua)
		case "es-mc":
			return union(union(sanJose, juevesSanto), inmaculadaConcepcion)
		case "es-md":
			return union(union(map[string]Date{"Fiesta de la Comunidad de Madrid": ruleDate(year, 5, 2)}, juevesSanto), santiagoApostol)
		case "es-ml":
			return union(union(juevesSanto, fiestaSacrificio), inmaculadaConcepcion)
		case "es-nc":
			return union(union(juevesSanto, lunesPascua), santiagoApostol)
		case "es-pv":
			return union(union(juevesSanto, lunesPascua), santiagoApostol)
		case "es-ri":
			return union(union(map[string]Date{"Lunes siguiente al Día de La Rioja": ruleDate(year, 6, 10)}, juevesSanto), lunesPascua)
		case "es-vc":
			return union(union(union(map[string]Date{"Día de la Comunidad Valenciana": ruleDate(year, 10, 9)}, sanJose), lunesPascua), sanJuan)
		case "":
			return map[string]Date{}
		default:
			return func() map[string]Date { panic(ruleFailure{ErrUnsupportedYear}) }()
		}
	}()
}
func (c spainRules) regionHolidays2025(year int) map[string]Date {
	var sanJose map[string]Date

	var juevesSanto map[string]Date

	var lunesPascua map[string]Date

	var fiestaSacrificio map[string]Date

	var sanJuan map[string]Date

	var santiagoApostol map[string]Date

	var inmaculadaConcepcion map[string]Date

	sanJose = map[string]Date{"San José": ruleDate(year, 3, 19)}
	juevesSanto = map[string]Date{"Jueves Santo": ruleDate(year, 4, 17)}
	lunesPascua = map[string]Date{"Lunes de Pascua": ruleDate(year, 4, 21)}
	fiestaSacrificio = map[string]Date{"Fiesta del Sacrificio Eid al-Adha": ruleDate(year, 6, 7)}
	sanJuan = map[string]Date{"San Juan": ruleDate(year, 6, 24)}
	santiagoApostol = map[string]Date{"Santiago Apóstol": ruleDate(year, 7, 25)}
	inmaculadaConcepcion = map[string]Date{"Lunes siguiente a la Inmaculada Concepción": ruleDate(year, 12, 8)}
	return func() map[string]Date {
		switch c.region {
		case "es-an":
			return union(union(map[string]Date{"Día de Andalucía": ruleDate(year, 2, 28)}, juevesSanto), inmaculadaConcepcion)
		case "es-ar":
			return union(union(map[string]Date{"San Jorge / Día de Aragón": ruleDate(year, 4, 23)}, juevesSanto), inmaculadaConcepcion)
		case "es-as":
			return union(union(map[string]Date{"Día de Asturias": ruleDate(year, 9, 8)}, juevesSanto), inmaculadaConcepcion)
		case "es-cb":
			return union(union(juevesSanto, lunesPascua), santiagoApostol)
		case "es-ce":
			return union(union(map[string]Date{"Nuestra Señora de África": ruleDate(year, 8, 5)}, juevesSanto), fiestaSacrificio)
		case "es-cl":
			return union(union(map[string]Date{"Fiesta de Castilla y León": ruleDate(year, 4, 23)}, juevesSanto), inmaculadaConcepcion)
		case "es-cm":
			return union(map[string]Date{"Corpus Christi": ruleDate(year, 6, 19),
				"Día de Castilla-La Mancha": ruleDate(year, 5, 31)}, juevesSanto)
		case "es-cn":
			return union(map[string]Date{"Día de Canarias": ruleDate(year, 5, 30)}, juevesSanto)
		case "es-ct":
			return union(union(map[string]Date{"Fiesta Nacional de Cataluña": ruleDate(year, 9, 11),
				"San Esteban": ruleDate(year, 12, 26)}, lunesPascua), sanJuan)
		case "es-ex":
			return union(union(map[string]Date{"Día de Extremadura": ruleDate(year, 9, 8)}, juevesSanto), inmaculadaConcepcion)
		case "es-ga":
			return union(map[string]Date{"Día de las Letras Gallegas": ruleDate(year, 5, 17),
				"Santiago Apóstol / Día de Galicia": ruleDate(year, 7, 25)}, juevesSanto)
		case "es-ib":
			return union(union(map[string]Date{"Día de les Illes Balears": ruleDate(year, 3, 1),
				"San Esteban": ruleDate(year, 12, 26)}, juevesSanto), lunesPascua)
		case "es-mc":
			return union(union(union(map[string]Date{"Día de la Región de Murcia": ruleDate(year, 6, 9)}, sanJose), juevesSanto), inmaculadaConcepcion)
		case "es-md":
			return union(union(map[string]Date{"Fiesta de la Comunidad de Madrid": ruleDate(year, 5, 2)}, juevesSanto), santiagoApostol)
		case "es-ml":
			return union(union(juevesSanto, fiestaSacrificio), inmaculadaConcepcion)
		case "es-nc":
			return union(union(union(map[string]Date{"Día de Navarra: San Francisco Javier": ruleDate(year, 12, 3)}, juevesSanto), lunesPascua), santiagoApostol)
		case "es-pv":
			return union(union(union(map[string]Date{"Día del País Vasco / Euskadiko Eguna": ruleDate(year, 10, 25)}, juevesSanto), lunesPascua), santiagoApostol)
		case "es-ri":
			return union(union(map[string]Date{"Lunes siguiente al Día de La Rioja": ruleDate(year, 6, 9)}, juevesSanto), lunesPascua)
		case "es-vc":
			return union(union(union(map[string]Date{"Día de la Comunidad Valenciana": ruleDate(year, 10, 9)}, sanJose), lunesPascua), sanJuan)
		case "":
			return map[string]Date{}
		default:
			return func() map[string]Date { panic(ruleFailure{ErrUnsupportedYear}) }()
		}
	}()
}
func (c spainRules) regionHolidays2026(year int) map[string]Date {
	var sanJose map[string]Date

	var juevesSanto map[string]Date

	var lunesPascua map[string]Date

	var eidAlAdha map[string]Date

	var sanJuan map[string]Date

	var santiagoApostol map[string]Date

	var trasladoTodosLosSantos map[string]Date

	var trasladoConstitucion map[string]Date

	sanJose = map[string]Date{"San José": ruleDate(year, 3, 19)}
	juevesSanto = map[string]Date{"Jueves Santo": ruleDate(year, 4, 2)}
	lunesPascua = map[string]Date{"Lunes de Pascua": ruleDate(year, 4, 6)}
	eidAlAdha = map[string]Date{"Eid al-Adha (Fiesta del Sacrificio)": ruleDate(year, 5, 27)}
	sanJuan = map[string]Date{"San Juan": ruleDate(year, 6, 24)}
	santiagoApostol = map[string]Date{"Santiago Apóstol": ruleDate(year, 7, 25)}
	trasladoTodosLosSantos = map[string]Date{"Traslado de Todos los Santos": ruleDate(year, 11, 2)}
	trasladoConstitucion = map[string]Date{"Traslado del Día de la Constitución": ruleDate(year, 12, 7)}
	return func() map[string]Date {
		switch c.region {
		case "es-an":
			return union(union(union(map[string]Date{"Día de Andalucía": ruleDate(year, 2, 28)}, juevesSanto), trasladoTodosLosSantos), trasladoConstitucion)
		case "es-ar":
			return union(union(union(map[string]Date{"San Jorge, Día de Aragón": ruleDate(year, 4, 23)}, juevesSanto), trasladoTodosLosSantos), trasladoConstitucion)
		case "es-as":
			return union(union(union(map[string]Date{"Día de Asturias": ruleDate(year, 9, 8)}, juevesSanto), trasladoTodosLosSantos), trasladoConstitucion)
		case "es-ib":
			return union(union(map[string]Date{"Lunes siguiente Día de les Illes Balears": ruleDate(year, 3, 2),
				"Segunda Fiesta de Navidad (Sant Esteve)": ruleDate(year, 12, 26)}, juevesSanto), lunesPascua)
		case "es-pv":
			return union(union(union(sanJose, juevesSanto), lunesPascua), santiagoApostol)
		case "es-cn":
			return union(union(map[string]Date{"Día de Canarias": ruleDate(year, 5, 30)}, juevesSanto), trasladoTodosLosSantos)
		case "es-cb":
			return union(union(map[string]Date{"Día de las Instituciones de Cantabria": ruleDate(year, 7, 28),
				"La Bien Aparecida": ruleDate(year, 9, 15)}, juevesSanto), trasladoConstitucion)
		case "es-cm":
			return union(union(union(map[string]Date{"Corpus Christi": ruleDate(year, 6, 4)}, juevesSanto), lunesPascua), trasladoTodosLosSantos)
		case "es-cl":
			return union(union(union(map[string]Date{"Fiesta de la Comunidad Autónoma": ruleDate(year, 4, 23)}, juevesSanto), trasladoTodosLosSantos), trasladoConstitucion)
		case "es-ct":
			return union(union(map[string]Date{"Diada Nacional de Cataluña": ruleDate(year, 9, 11),
				"Sant Esteve": ruleDate(year, 12, 26)}, lunesPascua), sanJuan)
		case "es-ex":
			return union(union(union(map[string]Date{"Día de Extremadura": ruleDate(year, 9, 8)}, juevesSanto), trasladoTodosLosSantos), trasladoConstitucion)
		case "es-ga":
			return union(union(union(map[string]Date{"Día Nacional de Galicia (Santiago Apóstol)": ruleDate(year, 7, 25)}, sanJose), juevesSanto), sanJuan)
		case "es-ri":
			return union(union(union(map[string]Date{"Día de La Rioja": ruleDate(year, 6, 9)}, juevesSanto), lunesPascua), trasladoConstitucion)
		case "es-md":
			return union(union(union(map[string]Date{"Fiesta de la Comunidad de Madrid": ruleDate(year, 5, 2)}, juevesSanto), trasladoTodosLosSantos), trasladoConstitucion)
		case "es-mc":
			return union(union(union(map[string]Date{"Día de la Región de Murcia": ruleDate(year, 6, 9)}, sanJose), juevesSanto), trasladoConstitucion)
		case "es-nc":
			return union(union(union(union(map[string]Date{"San Francisco Javier": ruleDate(year, 12, 3)}, sanJose), juevesSanto), lunesPascua), trasladoTodosLosSantos)
		case "es-vc":
			return union(union(union(map[string]Date{"Día de la Comunitat Valenciana": ruleDate(year, 10, 9)}, sanJose), lunesPascua), sanJuan)
		case "es-ce":
			return union(union(map[string]Date{"Nuestra Señora de África": ruleDate(year, 8, 5),
				"Día de Ceuta": ruleDate(year, 9, 2)}, juevesSanto), eidAlAdha)
		case "es-ml":
			return union(union(union(map[string]Date{"Eid al-Fitr": ruleDate(year, 3, 20),
				"Virgen de la Victoria": ruleDate(year, 9, 8),
				"Día de Melilla":        ruleDate(year, 9, 17)}, juevesSanto), eidAlAdha), trasladoConstitucion)
		case "":
			return map[string]Date{}
		default:
			return func() map[string]Date { panic(ruleFailure{ErrUnsupportedYear}) }()
		}
	}()
}
func (c spainRules) regionHolidays2027(year int) map[string]Date {
	var sanJose map[string]Date

	var juevesSanto map[string]Date

	var lunesPascua map[string]Date

	var eidAlAdha map[string]Date

	var sanJuan map[string]Date

	var lunesAsuncion map[string]Date

	sanJose = map[string]Date{"San José": ruleDate(year, 3, 19)}
	juevesSanto = map[string]Date{"Jueves Santo": ruleDate(year, 3, 25)}
	lunesPascua = map[string]Date{"Lunes de Pascua": ruleDate(year, 3, 29)}
	eidAlAdha = map[string]Date{"Eid al-Adha (Fiesta del Sacrificio)": ruleDate(year, 5, 17)}
	sanJuan = map[string]Date{"San Juan": ruleDate(year, 6, 24)}
	lunesAsuncion = map[string]Date{"Lunes siguiente a la Asunción de la Virgen": ruleDate(year, 8, 16)}
	return func() map[string]Date {
		switch c.region {
		case "es-an":
			return union(union(map[string]Date{"Día de Andalucía": ruleDate(year, 3, 1)}, juevesSanto), lunesAsuncion)
		case "es-ar":
			return union(union(map[string]Date{"San Jorge / Día de Aragón": ruleDate(year, 4, 23)}, juevesSanto), lunesAsuncion)
		case "es-as":
			return union(union(map[string]Date{"Día de Asturias": ruleDate(year, 9, 8)}, juevesSanto), lunesAsuncion)
		case "es-ib":
			return union(union(map[string]Date{"Día de les Illes Balears": ruleDate(year, 3, 1)}, juevesSanto), lunesPascua)
		case "es-pv":
			return union(union(map[string]Date{"Aniversario del primer Gobierno de Euskadi": ruleDate(year, 10, 7)}, juevesSanto), lunesPascua)
		case "es-cn":
			return union(juevesSanto, lunesAsuncion)
		case "es-cb":
			return union(map[string]Date{"Día de las Instituciones de Cantabria": ruleDate(year, 7, 28),
				"La Bien Aparecida": ruleDate(year, 9, 15)}, juevesSanto)
		case "es-cm":
			return union(map[string]Date{"Corpus Christi": ruleDate(year, 5, 27),
				"Día de Castilla-La Mancha": ruleDate(year, 5, 31)}, juevesSanto)
		case "es-cl":
			return union(union(map[string]Date{"Fiesta de Castilla y León": ruleDate(year, 4, 23)}, juevesSanto), lunesAsuncion)
		case "es-ct":
			return union(union(map[string]Date{"Fiesta Nacional de Cataluña": ruleDate(year, 9, 11)}, lunesPascua), sanJuan)
		case "es-ex":
			return union(map[string]Date{"Día de Extremadura": ruleDate(year, 9, 8),
				"Sustitución del 15 de agosto": ruleDate(year, 10, 11)}, juevesSanto)
		case "es-ga":
			return union(union(map[string]Date{"Día de las Letras Gallegas": ruleDate(year, 5, 17)}, sanJose), juevesSanto)
		case "es-ri":
			return union(union(map[string]Date{"Día de La Rioja": ruleDate(year, 6, 9)}, juevesSanto), lunesPascua)
		case "es-md":
			return union(union(sanJose, juevesSanto), lunesAsuncion)
		case "es-mc":
			return union(union(map[string]Date{"Día de la Región de Murcia": ruleDate(year, 6, 9)}, sanJose), juevesSanto)
		case "es-nc":
			return union(union(sanJose, juevesSanto), lunesPascua)
		case "es-vc":
			return union(union(map[string]Date{"Día de la Comunitat Valenciana": ruleDate(year, 10, 9)}, sanJose), lunesPascua)
		case "es-ce":
			return union(union(map[string]Date{"Nuestra Señora de África": ruleDate(year, 8, 5)}, juevesSanto), eidAlAdha)
		case "es-ml":
			return union(union(map[string]Date{"Eid al-Fitr": ruleDate(year, 3, 10)}, juevesSanto), eidAlAdha)
		case "":
			return map[string]Date{}
		default:
			return func() map[string]Date { panic(ruleFailure{ErrUnsupportedYear}) }()
		}
	}()
}
