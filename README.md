# Calculate public holidays for a country in Go

[![Latest version](https://img.shields.io/github/v/release/spatie/holidays-go?style=flat-square)](https://github.com/spatie/holidays-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/holidays-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/holidays-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/holidays-go.svg)](https://pkg.go.dev/github.com/spatie/holidays-go)

This package can calculate public holidays for a country.

```go
func showHolidays() error {
	items, err := holidays.Get("be", 2024)
	if err != nil {
		return err
	}

	fmt.Println(items[0].Name) // Nieuwjaar
	fmt.Println(items[0].Date) // 2024-01-01
	fmt.Println(items[0].Type) // national
	return nil
}
```

## Support us

[<img src="https://spatie.be/github-ad-image/holidays-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/holidays-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

You can install the package using Go modules:

```sh
go get github.com/spatie/holidays-go@v0.1.2
```

This package requires Go 1.27 or newer. It has no runtime dependencies on PHP, ICU, CGO or a web service.

## Supported countries

We support the countries listed by `holidays.Countries()`. If you want to add a country, please create a pull request. See [Adding a new country](#adding-a-new-country) for a guide.

Saudi Arabia supports 2020–2037 and statutory private-sector holidays. Taiwan uses the DGPA government-office calendar for 2020–2027 and the PHP package's incomplete legacy calendar outside that range. Lookup-backed countries may support fewer years. See [supported countries and limitations](docs/usage.md#supported-countries).

## Usage

```go
import "github.com/spatie/holidays-go"

func frenchHolidays() ([]holidays.Holiday, error) {
	return holidays.Get("be", 2024, func(c *holidays.Config) {
		c.Locale = "fr"
	})
}
```

`Get` returns a slice of `Holiday` values. Every holiday has a `Name`, `Date`, `Type` and optional `Region`. Use `For` for a reusable calendar or `New` to pass your own `Provider`.

```go
func regionalHolidays() ([]holidays.Holiday, error) {
	return holidays.Get("de", 2024, func(c *holidays.Config) {
		c.Region = "DE-BW"
		c.Types = []holidays.Type{holidays.Regional}
	})
}
```

See [usage](docs/usage.md) for date ranges, translations, regional holidays and upcoming holidays. The documentation is also available [on our website](https://spatie.be/docs/holidays-go/v1/introduction).

## Adding a new country

This is a community driven package. If you find any errors, please create a pull request with the fix, or at least open an issue.

Implement `holidays.Provider` or pass a `holidays.ProviderFunc` to `holidays.New`.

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
