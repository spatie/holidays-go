// Package holidays calculates public holidays for countries and their regions.
package holidays

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Errors can be tested with errors.Is.
var (
	ErrInvalidCountry       = errors.New("unknown country")
	ErrInvalidRegion        = errors.New("unknown region")
	ErrUnsupportedYear      = errors.New("unsupported year")
	ErrInvalidDate          = errors.New("invalid date")
	ErrInvalidCount         = errors.New("count must be positive")
	ErrInsufficientHolidays = errors.New("not enough holidays before year 10000")
)

// Type is the classification supplied by a country calendar.
type Type string

const (
	National  Type = "national"
	Regional  Type = "regional"
	Religious Type = "religious"
	Observed  Type = "observed"
	Bank      Type = "bank"
)

// Holiday is a named civil date. Multiple holidays may share a date.
type Holiday struct {
	Name   string  `json:"name"`
	Date   Date    `json:"date"`
	Type   Type    `json:"type"`
	Region *string `json:"region"`
}

// LongWeekend is a group of nearby holidays and their inclusive date span.
// It does not imply that every intervening day is a non-working day.
type LongWeekend struct {
	StartDate Date      `json:"startDate"`
	EndDate   Date      `json:"endDate"`
	DayCount  int       `json:"dayCount"`
	Holidays  []Holiday `json:"holidays"`
}

// Provider calculates holidays for one year. Implement it to add a country or
// decorate an existing calendar. Returned errors propagate through every query.
type Provider interface {
	Holidays(year int) ([]Holiday, error)
}

// ProviderFunc adapts a function to a Provider.
type ProviderFunc func(year int) ([]Holiday, error)

func (f ProviderFunc) Holidays(year int) ([]Holiday, error) { return f(year) }

// Calendar selects a provider and year. Its configuration methods return copies.
// Built-in calendars are safe for concurrent queries. A custom Provider must
// supply its own concurrency guarantees.
type Calendar struct {
	provider Provider
	year     int
	code     string
	locale   string
	region   string
}

// Config customizes a one-call Get query. A non-nil Provider replaces the
// country selected by code. Empty Types includes every holiday type.
type Config struct {
	Locale   string
	Region   string
	Types    []Type
	Provider Provider
}

// Get selects a country and returns its date-sorted holidays for year.
// Use For or New to reuse a calendar for other queries.
func Get(code string, year int, configure ...func(*Config)) ([]Holiday, error) {
	var config Config
	for _, change := range configure {
		change(&config)
	}
	var calendar Calendar
	var err error
	if config.Provider != nil {
		calendar, err = New(config.Provider, year)
	} else {
		calendar, err = For(code, year)
	}
	if err != nil {
		return nil, err
	}
	calendar, err = calendar.Locale(config.Locale).Region(config.Region)
	if err != nil {
		return nil, err
	}
	return calendar.Get(config.Types...)
}

// For selects a country using a case-insensitive code and an explicit year.
func For(code string, year int) (Calendar, error) {
	code = strings.ToLower(code)
	if code == "el" {
		code = "gr"
	}
	if !Has(code) {
		return Calendar{}, fmt.Errorf("%w: %q", ErrInvalidCountry, code)
	}
	c, err := New(builtinProvider{code: code}, year)
	c.code = code
	return c, err
}

// ForCurrentYear selects a country for the current local year.
func ForCurrentYear(code string) (Calendar, error) { return For(code, time.Now().Year()) }

// New selects a custom provider. Country rules, holiday types and region values
// remain under the provider's control.
func New(provider Provider, year int) (Calendar, error) {
	if year < 1 || year > 9999 {
		return Calendar{}, fmt.Errorf("%w: %d", ErrUnsupportedYear, year)
	}
	if provider == nil {
		return Calendar{}, errors.New("holidays: nil provider")
	}
	return Calendar{provider: provider, year: year}, nil
}

// Has reports whether the built-in registry recognizes a code.
func Has(code string) bool { _, ok := countryRegistry[strings.ToLower(code)]; return ok }

// Countries returns every supported country code, including Greece's el alias.
func Countries() []string {
	codes := make([]string, 0, len(countryRegistry))
	for code := range countryRegistry {
		codes = append(codes, code)
	}
	slices.Sort(codes)
	return codes
}

// Locale chooses a translation. Missing translations retain original names.
func (c Calendar) Locale(locale string) Calendar { c.locale = locale; return c }

// Region selects an exact, case-sensitive regional code. Countries without
// regional calendars ignore it, as they do in the PHP package.
func (c Calendar) Region(region string) (Calendar, error) {
	regions := c.Regions()
	if region != "" && len(regions) > 0 && !slices.Contains(regions, region) {
		return Calendar{}, fmt.Errorf("%w: %q", ErrInvalidRegion, region)
	}
	c.region = region
	if c.code != "" {
		c.provider = builtinProvider{code: c.code, region: region}
	}
	return c, nil
}

// Regions returns the region codes accepted by this built-in country.
func (c Calendar) Regions() []string {
	return slices.Clone(countryRegistry[c.code].regions)
}

// Holidays implements Provider so an existing Calendar can be decorated.
// Unlike Get, it accepts a year rather than using the selected year.
func (c Calendar) Holidays(year int) ([]Holiday, error) {
	if year < 1 || year > 9999 {
		return nil, fmt.Errorf("%w: %d", ErrUnsupportedYear, year)
	}
	items, err := c.provider.Holidays(year)
	if err != nil {
		return nil, err
	}
	items = slices.Clone(items)
	locale := c.locale
	if locale == "" {
		locale = countryRegistry[c.code].locale
	}
	translations := translationData[c.code][locale]
	for i := range items {
		if name, ok := translations[items[i].Name]; ok {
			items[i].Name = name
		}
		if items[i].Type == "" {
			items[i].Type = National
		}
		if items[i].Region != nil {
			region := *items[i].Region
			items[i].Region = &region
		}
	}
	slices.SortStableFunc(items, func(a, b Holiday) int { return a.Date.Compare(b.Date.Time) })
	return items, nil
}

// Get returns the selected year's holidays, optionally filtered by type.
func (c Calendar) Get(types ...Type) ([]Holiday, error) {
	items, err := c.Holidays(c.year)
	if err != nil {
		return nil, err
	}
	return filterTypes(items, types), nil
}

// InRange returns holidays between inclusive bounds. YYYY and YYYY-MM expand
// to the start of the first bound and end of the second, then reversed bounds
// are swapped, matching the PHP normalization order.
func (c Calendar) InRange(from, to string, types ...Type) ([]Holiday, error) {
	a, err := rangeDate(from, false)
	if err != nil {
		return nil, err
	}
	b, err := rangeDate(to, true)
	if err != nil {
		return nil, err
	}
	return c.Between(a, b, types...)
}

// Between is InRange for already parsed dates, with inclusive, swappable bounds.
func (c Calendar) Between(from, to Date, types ...Type) ([]Holiday, error) {
	if from.After(to) {
		from, to = to, from
	}
	items := []Holiday{}
	for year := from.Year(); year <= to.Year(); year++ {
		holidays, err := c.Holidays(year)
		if err != nil {
			return nil, err
		}
		for _, holiday := range holidays {
			if !holiday.Date.Before(from) && !holiday.Date.After(to) {
				items = append(items, holiday)
			}
		}
	}
	slices.SortStableFunc(items, func(a, b Holiday) int { return a.Date.Compare(b.Date.Time) })
	return filterTypes(items, types), nil
}

// Name returns the first holiday's name for a date, or an empty string if none.
func (c Calendar) Name(date Date) (string, error) {
	items, err := c.Holidays(date.Year())
	if err != nil {
		return "", err
	}
	for _, holiday := range items {
		if holiday.Date.Equal(date) {
			return holiday.Name, nil
		}
	}
	return "", nil
}

// IsHoliday reports whether a date has at least one holiday.
func (c Calendar) IsHoliday(date Date) (bool, error) {
	items, err := c.Holidays(date.Year())
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(items, func(h Holiday) bool { return h.Date.Equal(date) }), nil
}

// IsTodayHoliday checks today's date in the local timezone.
func (c Calendar) IsTodayHoliday() (bool, error) { return c.IsHoliday(DateFrom(time.Now())) }

// Upcoming returns the next count holidays, including today.
func (c Calendar) Upcoming(count int) ([]Holiday, error) {
	return c.UpcomingFrom(DateFrom(time.Now()), count)
}

// UpcomingFrom is Upcoming with an explicit starting date, useful with an
// application-controlled clock. It retains separate holidays sharing a date.
func (c Calendar) UpcomingFrom(from Date, count int) ([]Holiday, error) {
	if count < 1 {
		return nil, ErrInvalidCount
	}
	items := []Holiday{}
	for year := from.Year(); year <= 9999; year++ {
		holidays, err := c.Holidays(year)
		if err != nil {
			return nil, err
		}
		for _, holiday := range holidays {
			if !holiday.Date.Before(from) {
				items = append(items, holiday)
			}
			if len(items) == count {
				slices.SortStableFunc(items, func(a, b Holiday) int { return a.Date.Compare(b.Date.Time) })
				return items, nil
			}
		}
	}
	return nil, ErrInsufficientHolidays
}

// LongWeekends groups holidays separated by at most minimumDays days. A group
// needs at least two holidays and an inclusive span of at least minimumDays.
func (c Calendar) LongWeekends(minimumDays int) ([]LongWeekend, error) {
	if minimumDays < 1 {
		return nil, ErrInvalidCount
	}
	items, err := c.Get()
	if err != nil {
		return nil, err
	}
	weekends := []LongWeekend{}
	for start := 0; start < len(items); {
		end := start + 1
		for end < len(items) && daysBetween(items[end-1].Date, items[end].Date) <= minimumDays {
			end++
		}
		span := daysBetween(items[start].Date, items[end-1].Date) + 1
		if end-start >= 2 && span >= minimumDays {
			weekends = append(weekends, LongWeekend{items[start].Date, items[end-1].Date, span, slices.Clone(items[start:end])})
		}
		start = end
	}
	return weekends, nil
}

func filterTypes(items []Holiday, types []Type) []Holiday {
	if len(types) == 0 {
		return items
	}
	return slices.DeleteFunc(items, func(h Holiday) bool { return !slices.Contains(types, h.Type) })
}
func daysBetween(a, b Date) int { return int((b.Unix() - a.Unix()) / 86400) }
func makeHoliday(name string, date Date, kind Type, region string) Holiday {
	h := Holiday{Name: name, Date: date, Type: kind}
	if region != "" {
		h.Region = &region
	}
	return h
}
