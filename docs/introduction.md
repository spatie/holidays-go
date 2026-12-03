---
title: Introduction
weight: 1
---

This package can calculate public holidays for a country.

```go
import (
	"fmt"
	"github.com/spatie/holidays-go"
)

func showHolidays() error {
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
	return nil
}
```

The Go port includes all 105 codes in the PHP registry, nine regional calendars, the PHP translations, typed holidays and date-range queries. Chinese and Korean lunar calculations use embedded ICU-derived data. PHP and ICU are not required at runtime.

You can replace or extend a country by implementing a `Provider`. Built-in calendars are safe for concurrent reads and keep configuration local to each value.

Start with [installation and setup](installation-and-setup.md), then read [usage](usage.md).
