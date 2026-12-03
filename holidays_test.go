package holidays_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/spatie/holidays-go"
)

func TestGet(t *testing.T) {
	items, err := holidays.Get("BE", 2024)
	if err != nil || len(items) != 10 || items[0].Name != "Nieuwjaar" || items[0].Date.String() != "2024-01-01" {
		t.Fatalf("holidays = %v, %v", items, err)
	}
	items, err = holidays.Get("be", 2024, func(c *holidays.Config) { c.Locale = "fr" })
	if err != nil || len(items) != 10 || items[0].Name != "Jour de l'An" {
		t.Fatalf("translated = %v, %v", items, err)
	}
	items, err = holidays.Get("de", 2024, func(c *holidays.Config) { c.Region = "DE-BW" }, func(c *holidays.Config) { c.Types = []holidays.Type{holidays.Regional} })
	if err != nil || len(items) != 3 {
		t.Fatalf("regional = %v, %v", items, err)
	}
	for _, item := range items {
		if item.Region == nil || *item.Region != "DE-BW" || item.Type != holidays.Regional {
			t.Fatalf("regional holiday = %+v", item)
		}
	}
	for _, test := range []struct {
		code string
		year int
		want error
	}{
		{"unknown", 2024, holidays.ErrInvalidCountry},
		{"be", 0, holidays.ErrUnsupportedYear},
		{"sa", 2019, holidays.ErrUnsupportedYear},
	} {
		if items, err := holidays.Get(test.code, test.year); items != nil || !errors.Is(err, test.want) {
			t.Fatalf("%s/%d = %v, %v", test.code, test.year, items, err)
		}
	}
	if _, err := holidays.Get("de", 2024, func(c *holidays.Config) { c.Region = "invalid" }); !errors.Is(err, holidays.ErrInvalidRegion) {
		t.Fatal(err)
	}
	provider := holidays.ProviderFunc(func(year int) ([]holidays.Holiday, error) {
		return []holidays.Holiday{
			{Name: "Later", Date: holidays.DateFrom(time.Date(year, 7, 3, 0, 0, 0, 0, time.UTC)), Type: holidays.Bank},
			{Name: "Earlier", Date: holidays.DateFrom(time.Date(year, 3, 2, 0, 0, 0, 0, time.UTC))},
		}, nil
	})
	items, err = holidays.Get("custom", 2025, func(c *holidays.Config) { c.Provider = provider })
	if err != nil || len(items) != 2 || items[0].Name != "Earlier" || items[1].Date.String() != "2025-07-03" {
		t.Fatalf("custom provider = %v, %v", items, err)
	}
	want := errors.New("provider failed")
	_, err = holidays.Get("custom", 2025, func(c *holidays.Config) {
		c.Provider = holidays.ProviderFunc(func(int) ([]holidays.Holiday, error) { return nil, want })
	})
	if !errors.Is(err, want) {
		t.Fatalf("provider error = %v", err)
	}
}

func date(t *testing.T, input string) holidays.Date {
	t.Helper()
	d, err := holidays.ParseDate(input)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func calendar(t *testing.T, code string, year int) holidays.Calendar {
	t.Helper()
	c, err := holidays.For(code, year)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestQueries(t *testing.T) {
	c := calendar(t, "BE", 2024)
	items, err := c.Get()
	if err != nil || len(items) != 10 || items[0].Name != "Nieuwjaar" || items[0].Date.String() != "2024-01-01" {
		t.Fatalf("holidays = %v, %v", items, err)
	}
	translated, err := c.Locale("fr").Get()
	if err != nil || translated[0].Name != "Jour de l'An" {
		t.Fatalf("French holidays = %v, %v", translated, err)
	}
	unknown, _ := c.Locale("unknown").Get()
	if !reflect.DeepEqual(unknown, items) {
		t.Fatal("missing locale did not retain original names")
	}
	if name, err := c.Name(date(t, "2025-01-01")); err != nil || name != "Nieuwjaar" {
		t.Fatalf("other year name = %q, %v", name, err)
	}
	if name, err := c.Name(date(t, "2024-01-02")); err != nil || name != "" {
		t.Fatalf("ordinary date name = %q, %v", name, err)
	}
	if yes, err := c.IsHoliday(date(t, "2024-12-25")); err != nil || !yes {
		t.Fatalf("Christmas = %v, %v", yes, err)
	}
	if yes, err := c.IsHoliday(date(t, "2024-12-24")); err != nil || yes {
		t.Fatalf("Christmas Eve = %v, %v", yes, err)
	}
	for _, bounds := range [][2]string{{"2024-12", "2025-01"}, {"2025-01-31", "2024-12-01"}, {"2024-12-25", "2025-01-01"}} {
		got, err := c.InRange(bounds[0], bounds[1])
		if err != nil || len(got) != 2 || got[0].Date.String() != "2024-12-25" || got[1].Date.String() != "2025-01-01" {
			t.Fatalf("range %v = %v, %v", bounds, got, err)
		}
	}
	full, err := c.InRange("2024", "2025")
	if err != nil || len(full) != 20 {
		t.Fatalf("full years = %d, %v", len(full), err)
	}
	upcoming, err := c.UpcomingFrom(date(t, "2024-12-25"), 3)
	if err != nil || len(upcoming) != 3 || upcoming[0].Date.String() != "2024-12-25" || upcoming[2].Date.String() != "2025-04-21" {
		t.Fatalf("upcoming = %v, %v", upcoming, err)
	}
	data, err := json.Marshal(items[0])
	if err != nil || string(data) != `{"name":"Nieuwjaar","date":"2024-01-01","type":"national","region":null}` {
		t.Fatalf("JSON = %s, %v", data, err)
	}
}

func TestRegionsAndAliases(t *testing.T) {
	base := calendar(t, "de", 2024)
	regional, err := base.Region("DE-BW")
	if err != nil {
		t.Fatal(err)
	}
	items, err := regional.Get(holidays.Regional)
	if err != nil || len(items) != 3 {
		t.Fatalf("regional = %v, %v", items, err)
	}
	for _, h := range items {
		if h.Type != holidays.Regional || h.Region == nil || *h.Region != "DE-BW" {
			t.Fatalf("regional holiday = %+v", h)
		}
	}
	national, _ := base.Get(holidays.Regional)
	if len(national) != 0 {
		t.Fatal("Region modified the original calendar")
	}
	regions := base.Regions()
	regions[0] = "changed"
	if slices.Contains(base.Regions(), "changed") {
		t.Fatal("Regions exposed shared state")
	}
	portugal := calendar(t, "pt", 2024)
	if len(portugal.Regions()) != 308 {
		t.Fatal("missing Portuguese municipalities")
	}
	gr, _ := calendar(t, "gr", 2024).Get()
	el, _ := calendar(t, "EL", 2024).Get()
	if !reflect.DeepEqual(gr, el) || !holidays.Has("EL") || holidays.Has("unknown") || len(holidays.Countries()) != 105 {
		t.Fatal("country registry or alias differs")
	}
}

func TestCustomProvider(t *testing.T) {
	region := "CUSTOM"
	shared := []holidays.Holiday{
		{Name: "Final day", Date: date(t, "2024-04-05"), Type: holidays.Observed},
		{Name: "First day", Date: date(t, "2024-04-01"), Region: &region},
		{Name: "Same date", Date: date(t, "2024-04-01"), Type: holidays.Bank},
		{Name: "Separate", Date: date(t, "2024-04-10"), Type: holidays.Religious},
	}
	c, err := holidays.New(holidays.ProviderFunc(func(year int) ([]holidays.Holiday, error) { return shared, nil }), 2024)
	if err != nil {
		t.Fatal(err)
	}
	items, err := c.Get(holidays.National, holidays.Bank)
	if err != nil || len(items) != 2 || items[0].Name != "First day" || items[1].Name != "Same date" {
		t.Fatalf("custom filtered = %v, %v", items, err)
	}
	items[0].Name = "changed"
	*items[0].Region = "changed"
	if shared[1].Name != "First day" || region != "CUSTOM" || shared[0].Name != "Final day" {
		t.Fatal("query modified provider-owned data")
	}
	weekends, err := c.LongWeekends(4)
	if err != nil || len(weekends) != 1 || weekends[0].DayCount != 5 || len(weekends[0].Holidays) != 3 || weekends[0].EndDate.String() != "2024-04-05" {
		t.Fatalf("long weekends = %v, %v", weekends, err)
	}
	upcoming, err := c.UpcomingFrom(date(t, "2024-04-01"), 2)
	if err != nil || len(upcoming) != 2 || upcoming[0].Name != "First day" || upcoming[1].Name != "Same date" {
		t.Fatalf("custom upcoming = %v, %v", upcoming, err)
	}
	name, err := c.Name(date(t, "2024-04-01"))
	if err != nil || name != "First day" {
		t.Fatalf("custom name = %q, %v", name, err)
	}
	between, err := c.InRange("2024-04-01", "2024-04-05", holidays.Observed)
	if err != nil || len(between) != 1 || between[0].Name != "Final day" {
		t.Fatalf("custom range = %v, %v", between, err)
	}
	reversed, err := c.InRange("2024-04", "2024-03")
	if err != nil || len(reversed) != 2 || reversed[0].Date.String() != "2024-04-01" {
		t.Fatalf("reversed shorthand range = %v, %v", reversed, err)
	}
	base := calendar(t, "be", 2024)
	decorated, _ := holidays.New(holidays.ProviderFunc(func(year int) ([]holidays.Holiday, error) {
		h, err := base.Holidays(year)
		if err != nil {
			return nil, err
		}
		d, _ := holidays.NewDate(year, time.June, 12)
		return append(h, holidays.Holiday{Name: "Company day", Date: d}), nil
	}), 2024)
	if name, err := decorated.Name(date(t, "2025-06-12")); err != nil || name != "Company day" {
		t.Fatalf("decorated name = %q, %v", name, err)
	}
}

func TestErrors(t *testing.T) {
	if _, err := holidays.For("unknown", 2024); !errors.Is(err, holidays.ErrInvalidCountry) {
		t.Fatal(err)
	}
	if _, err := holidays.For("be", 0); !errors.Is(err, holidays.ErrUnsupportedYear) {
		t.Fatal(err)
	}
	if _, err := calendar(t, "de", 2024).Region("de-bw"); !errors.Is(err, holidays.ErrInvalidRegion) {
		t.Fatal(err)
	}
	if _, err := calendar(t, "sa", 2019).Get(); !errors.Is(err, holidays.ErrUnsupportedYear) {
		t.Fatal(err)
	}
	if _, err := calendar(t, "be", 2024).InRange("2024-02-30", "2025"); !errors.Is(err, holidays.ErrInvalidDate) {
		t.Fatal(err)
	}
	if _, err := calendar(t, "be", 2024).Upcoming(0); !errors.Is(err, holidays.ErrInvalidCount) {
		t.Fatal(err)
	}
	if _, err := calendar(t, "be", 2024).LongWeekends(-1); !errors.Is(err, holidays.ErrInvalidCount) {
		t.Fatal(err)
	}
	if _, err := calendar(t, "be", 9999).UpcomingFrom(date(t, "9999-12-26"), 1); !errors.Is(err, holidays.ErrInsufficientHolidays) {
		t.Fatal(err)
	}
	failure := errors.New("custom failure")
	c, _ := holidays.New(holidays.ProviderFunc(func(int) ([]holidays.Holiday, error) { return nil, failure }), 2024)
	_, a := c.Get()
	_, b := c.InRange("2024", "2025")
	_, d := c.Upcoming(1)
	_, e := c.LongWeekends(4)
	_, f := c.IsTodayHoliday()
	_, g := c.Name(date(t, "2024-01-01"))
	for _, err := range []error{a, b, d, e, f, g} {
		if !errors.Is(err, failure) {
			t.Fatalf("lost provider error: %v", err)
		}
	}
}

func TestDatesAndCalendarSystems(t *testing.T) {
	for _, input := range []string{"0000-01-01", "2023-02-29", "2024-13-01", "2024-1-01"} {
		if _, err := holidays.ParseDate(input); !errors.Is(err, holidays.ErrInvalidDate) {
			t.Fatalf("accepted %q", input)
		}
	}
	if _, err := holidays.NewDate(2023, time.February, 29); !errors.Is(err, holidays.ErrInvalidDate) {
		t.Fatal(err)
	}
	leap, err := holidays.NewDate(2024, time.February, 29)
	if err != nil || leap.AddDays(1).String() != "2024-03-01" {
		t.Fatalf("leap = %v, %v", leap, err)
	}
	local := time.Date(2024, 2, 29, 23, 30, 0, 0, time.FixedZone("offset", -8*3600))
	if got := holidays.DateFrom(local); got.String() != "2024-02-29" || !got.Equal(leap) {
		t.Fatal(got)
	}
	var decoded holidays.Date
	if err := json.Unmarshal([]byte(`"2024-02-29"`), &decoded); err != nil || !decoded.Equal(leap) {
		t.Fatalf("date JSON = %v, %v", decoded, err)
	}
	if holidays.Easter(2024).String() != "2024-03-31" || holidays.OrthodoxEaster(2024).String() != "2024-05-05" {
		t.Fatal("Easter differs")
	}
	for _, test := range []struct {
		year, month, day int
		system           holidays.LunarSystem
		want             string
	}{{2024, 1, 1, holidays.Chinese, "2024-02-10"}, {2024, 8, 15, holidays.Korean, "2024-09-17"}, {2023, 1, 1, holidays.Chinese, "2023-01-22"}} {
		got, err := holidays.LunarDate(test.year, test.month, test.day, test.system)
		if err != nil || got.String() != test.want {
			t.Fatalf("lunar %+v = %v, %v", test, got, err)
		}
	}
}

func TestConcurrentQueries(t *testing.T) {
	c, err := calendar(t, "pt", 2024).Region("PT-1106")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			for range 5 {
				items, err := c.Locale("en").Get()
				if err != nil || len(items) == 0 {
					t.Errorf("concurrent query = %v, %v", items, err)
				}
			}
		})
	}
	wg.Wait()
}

func Example() {
	calendar, err := holidays.For("be", 2024)
	if err != nil {
		panic(err)
	}
	items, err := calendar.Get()
	if err != nil {
		panic(err)
	}
	fmt.Println(items[0].Name, items[0].Date, items[0].Type)
	// Output: Nieuwjaar 2024-01-01 national
}
