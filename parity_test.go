package holidays_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/spatie/holidays-go"
)

func TestPHPParity(t *testing.T) {
	var fixture struct {
		Reference string
		Years     []int
		Rows      []struct {
			Country         string
			Region          *string
			Locale          *string
			SuccessfulYears int `json:"successful_years"`
			SHA256          string
		}
	}
	data, err := os.ReadFile("testdata/php-parity.json")
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Reference != "0fd2962c755d433a698e2a1bec9b76f3e756ebc5" {
		t.Fatalf("unexpected PHP reference %s", fixture.Reference)
	}
	for _, row := range fixture.Rows {
		name := fmt.Sprintf("%s/%v/%v", row.Country, optionalString(row.Region), optionalString(row.Locale))
		t.Run(name, func(t *testing.T) {
			hash := sha256.New()
			successful := 0
			for _, year := range fixture.Years {
				calendar, err := holidays.For(row.Country, year)
				if err != nil {
					t.Fatal(err)
				}
				if row.Region != nil {
					calendar, err = calendar.Region(*row.Region)
					if err != nil {
						t.Fatal(err)
					}
				}
				if row.Locale != nil {
					calendar = calendar.Locale(*row.Locale)
				}
				items, err := calendar.Get()
				if err != nil {
					fmt.Fprintln(hash, "error")
					continue
				}
				successful++
				slices.SortFunc(items, func(a, b holidays.Holiday) int {
					for _, pair := range [][2]string{{a.Date.String(), b.Date.String()}, {a.Name, b.Name}, {string(a.Type), string(b.Type)}, {optionalString(a.Region), optionalString(b.Region)}} {
						if cmp := strings.Compare(pair[0], pair[1]); cmp != 0 {
							return cmp
						}
					}
					return 0
				})
				values := make([]map[string]any, len(items))
				for i, h := range items {
					values[i] = map[string]any{"date": h.Date.String(), "name": h.Name, "region": h.Region, "type": h.Type}
				}
				var buffer bytes.Buffer
				encoder := json.NewEncoder(&buffer)
				encoder.SetEscapeHTML(false)
				if err := encoder.Encode(values); err != nil {
					t.Fatal(err)
				}
				hash.Write(buffer.Bytes())
			}
			if got := fmt.Sprintf("%x", hash.Sum(nil)); got != row.SHA256 || successful != row.SuccessfulYears {
				t.Errorf("got %s (%d successful years), want %s (%d successful years)", got, successful, row.SHA256, row.SuccessfulYears)
			}
		})
	}
	t.Logf("Checked %d country/region/locale configurations across %d years (%d calculations)", len(fixture.Rows), len(fixture.Years), len(fixture.Rows)*len(fixture.Years))
}

func optionalString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
