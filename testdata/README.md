# PHP reference and data provenance

Country rules, lookup tables and translations come from the MIT-licensed [spatie/holidays](https://github.com/spatie/holidays) at `0fd2962c755d433a698e2a1bec9b76f3e756ebc5`. The Rust port was an implementation reference, especially its rolling-hash parity fixture. The Go fixture was exported directly from the newer pinned PHP source rather than copied from Rust.

`php-parity.json` contains one SHA-256 digest per country, region and locale combination. For each year from 1901 through 2100, the exporter sorts tuples by date, name, type and nullable region. It hashes a compact JSON array with keys in date/name/region/type order, followed by a newline. Failed calculations hash `error` followed by a newline. The successful-year count is checked separately. All registered codes, every regional code, the default locale, every published locale and an unknown locale are covered.

## Regeneration

Use PHP 8.4.28 with `intl`, ICU 76.1 and the pinned PHP package's Composer dependencies. Install the `faketime` utility for a deterministic native clock. From this repository, with the PHP checkout at `../holidays`:

```sh
faketime '2024-01-01 00:00:00' php scripts/export-php.php ../holidays parity > testdata/php-parity.json
php scripts/export-php.php ../holidays lunar > lunar.bin
php scripts/export-php.php ../holidays taiwan > taiwan.json
php scripts/export-php.php ../holidays nepal > nepal.json
php scripts/export-php.php ../holidays translations > translations.json
go test -run TestPHPParity ./...
```

The exporter fixes Carbon's clock too. Freezing Carbon alone is not sufficient because Turkmenistan uses native `DateTime::createFromFormat`, which inherits the current time of day. Near UTC midnight, conversion to Ashgabat can select January 2 and a different Hijri year. Go deliberately chooses January 1 deterministically. Mexico's variable dates preserve PHP's previous-day conversion from UTC midnight to Mexico City. These are source-compatibility choices, not corrections to official calendars.

The export needs no network access after Composer dependencies are installed. Review source changes and independently verify affected dates before updating a fixture. A matching hash proves compatibility with the pinned PHP calculation, not that a jurisdiction's holiday law is current.

## Embedded data

`lunar.bin` contains two consecutive tables, Chinese then Korean. Each has 9,999 years × 12 ordinary lunar month starts, in related Gregorian year order from 1 through 9999. Each entry is a little-endian unsigned 16-bit day offset from January 1 of that year. The binary is 479,952 bytes. Chinese conversions use Shanghai, Korean conversions use Seoul. ICU's `r-M-d` parser supplies the month starts, so leap months are not selected. Day offsets reproduce ICU's lenient day overflow.

`taiwan.json` is PHP's official-calendar table for 2020–2027. `nepal.json` is the complete PHP result for 2024 and 2025. `translations.json` contains the published PHP translation dictionaries. All are embedded at compile time. Their coverage limitations are described in the usage documentation.
