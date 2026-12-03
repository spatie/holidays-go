---
title: Usage
weight: 3
---

You can get all holidays for a country by using `holidays.Get`. It returns a slice of `Holiday` values.

```go
import (
	"fmt"
	"github.com/spatie/holidays-go"
)

func showHolidays() error {
	items, err := holidays.Get("be", 2024)
	if err != nil {
		return err
	}

	for _, holiday := range items {
		fmt.Println(holiday.Name, holiday.Date, holiday.Type)
	}
	return nil
}
```

You can pass an [ISO 3166-1 alpha-2](https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2#Officially_assigned_code_elements) code. Use a configuration callback to select a language or region:

```go
func regionalHolidays() ([]holidays.Holiday, error) {
	return holidays.Get("de", 2024, func(c *holidays.Config) {
		c.Locale = "en"
		c.Region = "DE-BW"
		c.Types = []holidays.Type{holidays.Regional}
	})
}
```

Use `For` for a reusable calendar or `New` to pass your own `Provider`. Use `ForCurrentYear("be")` for the current year. For Greece, use the ISO code `gr`. The EU abbreviation `el` remains supported as an alias, and both codes are case-insensitive.

`Holiday` supports JSON encoding:

```go
func holidayJSON(item holidays.Holiday) ([]byte, error) {
	return json.Marshal(item)
}

// {"name":"Nieuwjaar","date":"2024-01-01","type":"national","region":null}
```

### Getting holidays for a specific year

```go
func holidaysForYear(year int) ([]holidays.Holiday, error) {
	return holidays.Get("be", year)
}
```

Countries with lookup tables return `ErrUnsupportedYear` when they cannot calculate a year.

### Getting holidays between two dates

The `InRange` method returns all holidays between two dates, inclusive. Dates are swappable. You can also use shorthand formats for full years or year-months:

```go
func holidayRange(calendar holidays.Calendar) ([]holidays.Holiday, error) {
	return calendar.InRange("2024-06", "2025-05")
}
```

Use `Between(from, to)` for two `Date` values. Invalid dates return an error.

### Getting holidays in a specific language

```go
func frenchHolidays() ([]holidays.Holiday, error) {
	return holidays.Get("be", 2024, func(c *holidays.Config) {
		c.Locale = "fr"
	})
}
```

If no translation exists for the given locale, the original holiday names are returned.

### Regional holidays

Some countries have region-specific holidays. Select a region using its exact, case-sensitive code:

```go
func regionalHolidays() ([]holidays.Holiday, error) {
	germany, err := holidays.For("de", 2024)
	if err != nil {
		return nil, err
	}
	badenWuerttemberg, err := germany.Region("DE-BW")
	if err != nil {
		return nil, err
	}
	fmt.Println(germany.Regions()) // [DE-BW DE-BY DE-BE ...]
	return badenWuerttemberg.Get()
}
```

An invalid regional code returns `ErrInvalidRegion`.

Portugal uses municipal holidays. Its regions are the municipalities, identified by `PT-` followed by the DICO code published by the INE. For example, select `PT-1106` for Lisboa. All 308 municipalities are supported. These are municipal codes, not ISO 3166-2 district codes. Without a region, only national holidays are returned. Holidays applying to the whole autonomous region of Madeira or the Azores are not currently included.

Countries that support regions are Australia, Bosnia and Herzegovina, Brazil, France, Germany, Malaysia, Portugal, Spain and Switzerland.

### Determining if a date is a holiday

```go
func newYearsDay(calendar holidays.Calendar) (bool, error) {
	day, err := holidays.ParseDate("2024-01-01")
	if err != nil {
		return false, err
	}
	return calendar.IsHoliday(day)
}
```

Use `ParseDate` for a date string or `DateFrom` to get the date from a `time.Time`.

### Determining if today is a holiday

```go
func todayIsHoliday(calendar holidays.Calendar) (bool, error) {
	return calendar.IsTodayHoliday()
}
```

Today uses the local system clock.

### Getting upcoming holidays

```go
func upcoming(calendar holidays.Calendar, day holidays.Date) ([]holidays.Holiday, error) {
	return calendar.UpcomingFrom(day, 3)
}
```

This returns the next three holidays, including the starting date. Use `Upcoming(3)` to start from today.

### Getting long weekends

```go
func showLongWeekends() error {
	germany, err := holidays.For("de", 2024)
	if err != nil {
		return err
	}
	weekends, err := germany.LongWeekends(4)
	if err != nil {
		return err
	}

	for _, weekend := range weekends {
		fmt.Println(weekend.StartDate, weekend.EndDate, weekend.DayCount)
		fmt.Println(weekend.Holidays)
	}
	return nil
}
```

Pass the minimum number of days to `LongWeekends`. Like PHP, this groups neighboring holidays. It does not add ordinary Saturdays or Sundays to the result.

### Getting the name of a holiday

```go
func holidayName(calendar holidays.Calendar, day holidays.Date) (string, error) {
	return calendar.Name(day)
}
```

Returns the first holiday's name when several share a date, or an empty string when there is no holiday.

### Determining whether a country is supported

```go
func supportedCountries() {
	fmt.Println(holidays.Has("be"))      // true
	fmt.Println(holidays.Has("unknown")) // false
	fmt.Println(holidays.Countries())    // sorted country codes
}
```

### Holiday types

Available types are `National`, `Regional`, `Religious`, `Observed` and `Bank`. Pass one or more types to `Get`, `InRange` or `Between` to filter results:

```go
func nationalAndObserved(calendar holidays.Calendar) ([]holidays.Holiday, error) {
	return calendar.Get(holidays.National, holidays.Observed)
}
```

### Supported countries

We support the countries listed by `holidays.Countries()`. If you want to add a country, please create a pull request. See [Adding a new country](adding-a-country.md) for a guide.

Saudi Arabia (`sa`) supports 2020–2037 and returns statutory private-sector holidays under Article 24 of the Saudi Labor Law's implementing regulations. Eid dates follow Umm al-Qura. Eid al-Fitr leave begins the day after 29 Ramadan, which may be before 1 Shawwal. Public-sector and banking periods and employer-specific compensatory days are not included.

Taiwan (`tw`) follows the DGPA government-office calendar for 2020–2027, including compensatory and adjusted days off as `Observed`. Ordinary weekends and make-up working Saturdays are not listed. Holidays sharing a date are returned separately. This is not a private-sector employment calendar. Labor Day was already a workers' holiday before it became a government-office holiday in 2026.

Outside 2020–2027, Taiwan retains the PHP package's legacy calculation. It returns New Year's Day, Peace Memorial Day, Children's Day, National Day, the first three days of Lunar New Year, Dragon Boat Festival and Mid-Autumn Festival. Those years are incomplete official calendars.

Nepal has published tables for 2024 and 2025. Other years return only International Labor Day and Christmas. Country support does not promise complete official coverage for every historical or future year.
