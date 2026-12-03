package holidays

type englandRules struct{ ruleContext }

func (c englandRules) allHolidays(year int) []Holiday {
	return (walesRules(c)).allHolidays(year)
}
