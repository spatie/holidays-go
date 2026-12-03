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

See [supported countries](usage.md#supported-countries) for the available calendars.
