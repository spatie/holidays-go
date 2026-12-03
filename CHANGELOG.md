# Changelog

## v0.1.2 - 2026-12-03

- Add `Get(code, year, configure...)` for one-call holiday queries with locale, region, type filters and custom providers.
- Keep reusable calendars and their existing queries unchanged.
- Simplify the getting-started examples.

## v0.1.1 - 2026-12-03

- Preserve the original panic value when an unexpected built-in calculation panic occurs.
- Remove unused translated helpers and simplify declarations without changing holiday results.
- Document staticcheck alongside the existing race tests and vet checks.

## v0.1.0 - 2026-12-02

- Initial Go port of Spatie Holidays, with all 105 PHP registry codes, regional calendars and translations.
- Typed holidays, inclusive ranges, upcoming holidays, long-weekend groups and date-only JSON.
- Replaceable country providers and immutable calendar configuration.
- Pure Go country rules and embedded Chinese and Korean lunar data, without runtime PHP or ICU dependencies.
- PHP parity fixtures covering 1,237 country, region and locale configurations from 1901 through 2100.
