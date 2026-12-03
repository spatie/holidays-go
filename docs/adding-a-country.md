---
title: Adding a new country
weight: 4
---

This is a community driven package. If you find any errors, please create a pull request with the fix, or at least open an issue.

### Basic country

Implement `Provider.Holidays(year int) ([]Holiday, error)`. `ProviderFunc` adapts a function when you do not need a struct:

```go
func customHolidays() ([]holidays.Holiday, error) {
	provider := holidays.ProviderFunc(func(year int) ([]holidays.Holiday, error) {
		newYear, err := holidays.NewDate(year, time.January, 1)
		if err != nil {
			return nil, err
		}
		return []holidays.Holiday{
			{Name: "New Year's Day", Date: newYear, Type: holidays.National},
			{Name: "Easter Monday", Date: holidays.Easter(year).AddDays(1), Type: holidays.Religious},
		}, nil
	})

	calendar, err := holidays.New(provider, 2024)
	if err != nil {
		return nil, err
	}
	return calendar.Get()
}
```

Omitting `Type` defaults it to `National`.

For Easter-based holidays, use `Easter(year)` or `OrthodoxEaster(year)`. For relative dates, use `time.Date`, `Weekday` and `AddDays`.

### Register your country

Applications pass custom providers to `New`. No global registration is needed. A provider can wrap an existing calendar, which itself implements `Provider`:

```go
func companyCalendar() (holidays.Calendar, error) {
	belgium, err := holidays.For("be", 2024)
	if err != nil {
		return holidays.Calendar{}, err
	}
	provider := holidays.ProviderFunc(func(year int) ([]holidays.Holiday, error) {
		items, err := belgium.Holidays(year)
		if err != nil {
			return nil, err
		}
		companyDay, err := holidays.NewDate(year, time.June, 12)
		if err != nil {
			return nil, err
		}
		return append(items, holidays.Holiday{Name: "Company day", Date: companyDay}), nil
	})
	return holidays.New(provider, 2024)
}
```

For a contribution to the built-in registry, add a country rule file and an entry in `countries.go`. Add locale data to `translations.json` if needed. Country rules and lookup tables remain ordinary editable Go source.

### Regional holidays

Keep custom regional settings on your provider struct or in a closure. Validate the region in your constructor, then return its national and regional holidays together:

```go
func regionalDay(day holidays.Date) holidays.Holiday {
	region := "XX-A"
	return holidays.Holiday{
		Name: "Regional Day", Date: day, Type: holidays.Regional, Region: &region,
	}
}
```

`Calendar.Region` selects built-in regions. Custom providers manage their own region settings.

### Observed holidays

Return both the original holiday and its observed day when your rules require both:

```go
func observedNewYear(newYear holidays.Date) []holidays.Holiday {
	items := []holidays.Holiday{{Name: "New Year's Day", Date: newYear}}
	if newYear.Weekday() == time.Sunday {
		items = append(items, holidays.Holiday{
			Name: "New Year's Day (Observed)",
			Date: newYear.AddDays(1),
			Type: holidays.Observed,
		})
	}
	return items
}
```

Observed policies differ by country. The PHP helpers move weekend dates to Monday, Sunday to Monday, or Christmas and Boxing Day forward two days. Express the actual policy in your provider, including collision handling where needed.

### Holiday types

Set `Holiday.Type` to `National`, `Regional`, `Religious`, `Observed` or `Bank`. A regional holiday may also set `Region` to a code pointer. Callers can filter any provider's results using `Get`, `InRange` or `Between`.

### Calendar systems

Use `LunarDate(year, month, day, Chinese)` or `LunarDate(year, month, day, Korean)` for Chinese or Korean lunar dates.

Countries using announced Islamic, Indian or Nepali holidays can keep lookup tables in the provider. Return an error wrapping `ErrUnsupportedYear` outside the supported range. Expand multi-day holidays with `AddDays`.

### Translations

Built-in translations live in `translations.json`, grouped by country code, locale and original holiday name. Keys must match the names returned by the rules. Missing entries retain the original name.

Custom providers can keep a locale field or wrap another provider and translate its returned names. A custom provider owns its translations rather than adding mutable global data.

### Testing

Create a test file beside the country file and check the returned names and dates.
Run `go test -race ./...` and verify the results against the country's official calendar.
