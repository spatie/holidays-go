# Calculate public holidays for a country in Go

[![Latest version](https://img.shields.io/github/v/release/spatie/holidays-go?style=flat-square)](https://github.com/spatie/holidays-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/holidays-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/holidays-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/holidays-go.svg)](https://pkg.go.dev/github.com/spatie/holidays-go)

This package can calculate public holidays for a country.

```go
calendar, err := holidays.For("be", 2024)
if err != nil {
    return err
}

items, err := calendar.Get()
if err != nil {
    return err
}

fmt.Println(items[0].Name) // Nieuwjaar
fmt.Println(items[0].Date) // 2024-01-01
fmt.Println(items[0].Type) // national
```

## Support us

[<img src="https://spatie.be/github-ad-image/holidays-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/holidays-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

You can install the package using Go modules:

```sh
go get github.com/spatie/holidays-go@v0.1.1
```

This package requires Go 1.27 or newer. It has no runtime dependencies on PHP, ICU, CGO or a web service.

## Supported countries

We support the same 105 country codes as [spatie/holidays](https://github.com/spatie/holidays), including Greece's `el` alias and the four UK constituent calendars. Use `holidays.Countries()` to list them and `holidays.Has("be")` to check a code. Country codes are case-insensitive. Region codes are case-sensitive.

Countries with regional holidays are Australia, Bosnia and Herzegovina, Brazil, France, Germany, Malaysia, Portugal, Spain and Switzerland. Portugal includes all 308 municipalities using `PT-` plus their DICO code, not ISO district codes.

Saudi Arabia supports 2020–2037 and statutory private-sector holidays. Taiwan uses the DGPA government-office calendar for 2020–2027 and the PHP package's incomplete legacy calendar outside that range. Lookup-backed countries may support fewer years. See [supported countries and limitations](docs/usage.md#supported-countries).

## Usage

```go
import "github.com/spatie/holidays-go"

calendar, err := holidays.For("be", 2024)
if err != nil {
    return err
}

items, err := calendar.Locale("fr").Get()
if err != nil {
    return err
}

fmt.Println(items[0].Name) // Jour de l'An
```

`Get` returns a date-sorted `[]holidays.Holiday`. Every holiday has a `Name`, date-only `Date`, `Type` and optional `Region`. Configuration methods return copies, so configuring one calendar does not change another.

```go
calendar, err := holidays.For("de", 2024)
if err != nil {
    return err
}
calendar, err = calendar.Region("DE-BW")
if err != nil {
    return err
}

items, err := calendar.Get(holidays.Regional)
items, err = calendar.InRange("2024-12", "2025-01")
items, err = calendar.Upcoming(3)
weekends, err := calendar.LongWeekends(4)
```

See [usage](docs/usage.md) for inclusive ranges, translations, regional holidays, date queries, upcoming holidays, long weekends, JSON and error handling. The [website documentation](https://spatie.be/docs/holidays-go/v1/introduction) uses `main` as `v1`, independently of Go's `v0.1.x` release series.

## Adding a new country

This is a community driven package. If you find any errors, please create a pull request with the fix, or at least open an issue.

Implement `holidays.Provider` or pass a `holidays.ProviderFunc` to `holidays.New`. You can replace all country rules or decorate an existing calendar. Your provider is used by every query, including cross-year ranges and upcoming holidays. There is no mutable global registry.

See [adding a new country](docs/adding-a-country.md) for custom calendars, regional and observed holidays, calendar systems, translations and tests.

## Testing

```sh
go vet ./...
go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Upgrading

The first release is `v0.1.0`. Later releases advance only the patch version, including breaking changes. Read the changelog before upgrading.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/holidays-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
