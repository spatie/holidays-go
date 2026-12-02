package holidays

type englandRules struct{ ruleContext }

func (c englandRules) allHolidays(year int) []Holiday {
	return (walesRules{c.ruleContext}).allHolidays(year)
}
func (c englandRules) observedHolidays(year int) []Holiday {
	return (walesRules{c.ruleContext}).observedHolidays(year)
}
func (c englandRules) variableHolidays(year int) []Holiday {
	return (walesRules{c.ruleContext}).variableHolidays(year)
}
func (c englandRules) earlyMayBankHoliday(year int) []Holiday {
	return (walesRules{c.ruleContext}).earlyMayBankHoliday(year)
}
func (c englandRules) oneOffHolidays(year int) []Holiday {
	return (walesRules{c.ruleContext}).oneOffHolidays(year)
}
