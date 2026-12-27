package testdata_test

import (
	"fmt"
	"strings"

	testdata "github.com/coreyhaines31/go-test-data"
)

func Example() {
	r := testdata.FromSeed("demo") // or FromU64(42), FromText("x")
	fmt.Println(r.FullName())
	fmt.Println(r.EmailFor("Ana", "Lee")) // ana.lee@example.org and similar
	home := r.Address()                   // Address{Street, City, State, PostalCode}
	fmt.Println(home)

	from, _ := testdata.ParseDate("2020-01-01")
	to, _ := testdata.ParseDate("2026-12-31")
	fmt.Println(r.Date(from, to)) // uniform and inclusive

	// 5 people with birth dates in the 1990s.
	options := testdata.PersonOptions{BirthFrom: testdata.Date{Year: 1990, Month: 1, Day: 1}, BirthTo: testdata.Date{Year: 1999, Month: 12, Day: 31}}
	var records []testdata.Record
	for _, p := range testdata.People("42", 5, options) {
		records = append(records, p.Record())
	}
	csv := testdata.Render(records, testdata.CSV, true)
	fmt.Println(strings.Count(csv, "\n"), "CSV lines")
	// Output:
	// Malik Williams
	// ana.lee@example.com
	// 5751 Laurel Dr, Hazelbrook, TN 43984
	// 2021-08-16
	// 6 CSV lines
}
