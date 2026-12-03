---
title: Testing
weight: 90
---

Run `go test -race ./...` to execute the tests and examples. Run `go vet ./...` for static checks and `go mod tidy -diff` to check dependency metadata. Format code with `gofmt -w .`.

Run `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...` for additional correctness and idiomatic Go checks.

The public API tests cover queries, regions, translations, JSON, errors, date boundaries, concurrent reads and real provider replacement. `Example` is compiled and executed by `go test`.

`TestPHPParity` compares 1,237 country, region and locale configurations across 1901–2100, totaling 247,400 calculations. It checks names, dates, types, regions and which years fail, against independently exported PHP results. This verifies compatibility, not the legal completeness of every country's calendar.

The reference is [spatie/holidays at 0fd2962](https://github.com/spatie/holidays/commit/0fd2962c755d433a698e2a1bec9b76f3e756ebc5), using PHP 8.4.28, ICU 76.1, UTC and a clock fixed at midnight on January 1, 2024. The Rust port supplied implementation lessons and its parity-fixture approach. The current PHP source remains authoritative.

See [testdata/README.md](https://github.com/spatie/holidays-go/blob/main/testdata/README.md) for fixture and lunar-data provenance, regeneration commands and clock-dependent PHP behavior. PHP is only needed for maintenance exports, not for running this module or its Go tests.
