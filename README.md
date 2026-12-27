# go-test-data

A seeded fake data generator for Go: names, email addresses, US-style street addresses, cities, postal codes, phone numbers, company names, dates, and whole person records. The same seed gives the same values on every run and platform, so fixtures, tests, and demos stay reproducible.

This is the Go version of [blood-test-data](https://github.com/coreyhaines31/blood-test-data), with the same generator, word lists, CLI, and output: a given seed prints byte-identical text, JSON, and CSV in both. A Rust version is [rust-test-data](https://github.com/coreyhaines31/rust-test-data).

It is a library that other Go code can import, plus a small `testdata` command-line tool. It makes no network calls, reads no clock or system randomness, and needs no account or service. It has no dependencies outside the Go standard library.

## Generated data cannot reach real people

- Emails use only `example.com`, `example.org`, and `example.net`, which RFC 2606 and RFC 6761 reserve for documentation.
- Phone numbers use `555-0100` through `555-0199`, the range the North American Numbering Plan reserves for fictional use, in the form `(AAA) 555-01NN`. Area codes never take the `N11` service form.
- Cities and companies are assembled from generic words, so they are made up. Street names and ZIP-style codes look real and may match a real street or ZIP code, but never a real person's full address and name.

## Build

You need Go 1.24 or newer.

```sh
go test ./... ./cmd/testdata
go build -o build/testdata ./cmd/testdata
sh tools/smoke.sh build/testdata
```

Or install the CLI:

```sh
go install github.com/coreyhaines31/go-test-data/cmd/testdata@latest
```

The module root is the library (package `testdata`, import path `github.com/coreyhaines31/go-test-data`), and `cmd/testdata` is the program. The go tool skips directories named `testdata` in patterns such as `./...`, so name `./cmd/testdata` explicitly when you build or vet it. Its logic and tests live in `internal/cli`, which `./...` covers.

## CLI

```sh
testdata person --seed 42
testdata people --seed 42 --count 5 --format csv
testdata email --seed "demo"
testdata date --seed 7 --from 2020-01-01 --to 2026-12-31
testdata person --seed 42 --json
```

```text
$ testdata person --seed 42
first_name: Anna
last_name: Collins
full_name: Anna Collins
email: anna.collins@example.com
phone: (250) 555-0162
street: 9083 Union Ave
city: Rockwood
state: NV
postal_code: 43699
birth_date: 1962-01-11

$ testdata email --seed demo --json
{"email": "malik.williams@example.com"}

$ testdata company --seed 2 --count 4 --format csv
company
Fern Ventures
Pine Software Co.
"Perez, Flores & Miller"
Ridge Tools
```

Kinds: `person`, `people`, `first-name`, `last-name`, `name`, `email`, `phone`, `street`, `city`, `state`, `postal-code`, `address`, `company`, `date`.

| Option | Meaning |
|---|---|
| `--seed <S>` | Integer or text seed, default `0`. Digits that fit in 64 bits are that integer; anything else is hashed as text. |
| `--count <N>` | How many values or records, 0 to 100000. `people` defaults to 10, every other kind to 1. |
| `--format <F>` | `text` (default), `json`, or `csv`. |
| `--json` | Same as `--format json`. |
| `--from`, `--to` | Inclusive date range, `YYYY-MM-DD`. For `date` the default is 2000-01-01 to 2026-12-31; for the birth dates of `person` and `people` it is 1950-01-01 to 2005-12-31. |
| `-h`, `--help`, `--version` | Help and version. |

Options also accept `--name=value`. JSON prints one object for a single value and an array when the kind is `people` or `--count` is given. CSV prints a header row and quotes fields per RFC 4180. The exit status is 0 on success and 2 on bad input, such as an unknown kind or option, a bad number, date, or format, or `--from` after `--to`; the message goes to stderr.

`testdata person --seed 42` prints the same person as the first record of `testdata people --seed 42`, because records are drawn in order from one generator.

## Library

```sh
go get github.com/coreyhaines31/go-test-data
```

Every generator is a method on `*testdata.Rng` and draws from it:

```go
package app

import (
	"fmt"

	testdata "github.com/coreyhaines31/go-test-data"
)

func fixtures() error {
	r := testdata.FromSeed("demo") // or FromU64(42), FromText("x")
	name := r.FullName()
	email := r.EmailFor("Ana", "Lee") // ana.lee@example.org and similar
	home := r.Address()               // Address{Street, City, State, PostalCode}
	fmt.Println(name, email, home)    // home prints as "482 Maple Ave, Cedarbrook, OR 97123"

	from, err := testdata.ParseDate("2020-01-01")
	if err != nil {
		return err
	}
	to, err := testdata.ParseDate("2026-12-31")
	if err != nil {
		return err
	}
	day := r.Date(from, to) // uniform and inclusive
	fmt.Println(day)        // YYYY-MM-DD

	// 5 people with birth dates in the 1990s.
	options := testdata.PersonOptions{
		BirthFrom: testdata.Date{Year: 1990, Month: 1, Day: 1},
		BirthTo:   testdata.Date{Year: 1999, Month: 12, Day: 31},
	}
	var records []testdata.Record
	for _, p := range testdata.People("42", 5, options) {
		records = append(records, p.Record())
	}
	fmt.Print(testdata.Render(records, testdata.CSV, true)) // a header and 5 rows
	return nil
}
```

Main entry points (see the doc comments for the rest):

- `FromSeed`, `FromU64`, `FromText`, `FNV1a`, and the `Rng` methods `NextU64`, `Below`, `Between`, `Pick`
- `Rng` generators: `FirstName`, `LastName`, `FullName`, `Email`, `EmailFor`, `Phone`, `Street`, `City`, `State`, `PostalCode`, `Address`, `Company`, `Date`, `Person`; and `People`
- `ParseDate`, `NewDate`, `Date.String`, `Date.Days`, `DateFromDays`, `IsLeapYear`, `DaysInMonth`
- `ParseFormat`, `Person.Record`, `SingleRecord`, `Render`, `CSVField`, `JSONString`

`ParseDate`, `NewDate` and `ParseFormat` return a `*DateError` or `*FormatError`. `Below(0)`, `Between` with `lo > hi`, `Pick` of an empty slice, and `Date` or `Person` with a reversed range panic, since they are programming errors. A zero `PersonOptions` field takes its default.

## How the randomness works

The generator is SplitMix64 (Steele, Lea and Flood, 2014): a 64-bit counter advanced by `0x9E3779B97F4A7C15`, then mixed. Integer seeds become the starting state directly. Text seeds are hashed with 64-bit FNV-1a over their UTF-8 bytes. Bounded draws reject the short biased tail of the 64-bit range, so `Between(1, 6)` is exactly uniform. Everything is fixed-width integer arithmetic, so output is the same on every platform. The tests check SplitMix64 against its published reference outputs, and compare the CLI with output recorded from the Blood version in [`testdata/blood-cli.json`](testdata/blood-cli.json).

SplitMix64 is not cryptographic. Do not use this library for passwords, tokens, or anything secret.

## Limits of v1

- US English only: US-style names, addresses with USPS state codes, ZIP-style postal codes, and North American phone numbers. There is no locale option yet.
- Names are drawn uniformly from short lists (120 given names, 106 family names), not weighted by real frequency, so repeats show up after a few hundred records.
- Street numbers, cities, states, and ZIP-style codes are drawn independently, so a city does not match its state or ZIP code.
- Dates are calendar dates from year 1 to 9999 with no time of day or time zone.
- Changing a word list changes generated output for every seed. Output for a given seed is stable within a release, not guaranteed across releases.
- No custom word lists, templates, or other record types yet.

## Data source and license

All word lists in [`data.go`](data.go) (given names, family names, street names, city and company name parts) were written by hand for blood-test-data and are the same lists, item for item and in the same order. They were not copied from any faker library, census file, or other dataset, and they are released under this project's MIT license. The two-letter state codes, street suffix abbreviations, reserved email domains, and reserved phone range encode public standard definitions (USPS, RFC 2606, RFC 6761, and the North American Numbering Plan). [`testdata/NOTICE`](testdata/NOTICE) records the same.

## License

MIT. See [LICENSE](LICENSE). Copyright (c) 2026 Corey Haines.

## Related

[TestDummy](https://github.com/coreyhaines31/testdummy) is a Chrome extension that fills forms with test data on local and staging sites.

## Other Go base libraries

- [go-currency](https://github.com/coreyhaines31/go-currency): looks up ISO 4217 currencies and their minor units, and rounds and formats an amount for a locale
- [go-countries](https://github.com/coreyhaines31/go-countries): normalizes country names and codes to ISO 3166 codes and lists states and provinces
- [go-language-tags](https://github.com/coreyhaines31/go-language-tags): parses and canonicalizes BCP 47 language tags and reports the language and script
- [go-units](https://github.com/coreyhaines31/go-units): converts and formats length, mass, volume, temperature, and data sizes
- [go-holidays](https://github.com/coreyhaines31/go-holidays): checks public holidays and business days for a country and adds a number of business days
- [go-recurrence](https://github.com/coreyhaines31/go-recurrence): parses an iCalendar RRULE and lists the dates it produces
- [go-file-types](https://github.com/coreyhaines31/go-file-types): identifies a file from its leading bytes and extension and returns the MIME type
- [go-slugs](https://github.com/coreyhaines31/go-slugs): turns a title into a URL slug, including accents and non-Latin scripts
- [go-cron](https://github.com/coreyhaines31/go-cron): parses a cron expression and returns the next run times
