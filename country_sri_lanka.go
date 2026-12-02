package holidays

type sriLankaRules struct{ ruleContext }

func (c sriLankaRules) allHolidays(year int) []Holiday {

	panic(ruleFailure{ErrUnsupportedYear})
}
