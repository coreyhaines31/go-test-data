// Package cli is the testdata command-line program. It lives outside cmd/testdata because
// the go tool skips directories named testdata in package patterns such as ./..., so tests
// and vet reach it here.
package cli

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	testdata "github.com/coreyhaines31/go-test-data"
)

const version = "0.1.0"

// usage has no trailing newline, like the Blood CLI's help output.
const usage = `testdata: seeded fake test data (names, emails, addresses, phones, companies, dates)

Usage: testdata <kind> [options]

Kinds:
  person        one person record (name, email, phone, address, birth date)
  people        several person records (default --count 10)
  first-name    a given name
  last-name     a family name
  name          a given name and a family name
  email         an email address at example.com, example.org or example.net
  phone         a phone number in the fictional 555-0100 to 555-0199 range
  street        a house number and street
  city          a made-up city name
  state         a US state code
  postal-code   a five-digit ZIP-style code
  address       a full US-style address
  company       a made-up company name
  date          a date between --from and --to

Options:
  --seed <S>      integer or text seed (default 0); the same seed gives the same output
  --count <N>     how many values or records, 0 to 100000
  --format <F>    text (default), json, or csv
  --json          same as --format json
  --from <DATE>   earliest date, YYYY-MM-DD (date: 2000-01-01, birth dates: 1950-01-01)
  --to <DATE>     latest date, YYYY-MM-DD (date: 2026-12-31, birth dates: 2005-12-31)
  -h, --help      show this help
  --version       show the version

Exit status: 0 on success, 2 on bad input.`

const maxCount = 100000

var kinds = []string{
	"person", "people", "first-name", "last-name", "name", "email", "phone", "street",
	"city", "state", "postal-code", "address", "company", "date",
}

// outcome is what a run prints and its exit status.
type outcome struct {
	stdout string
	stderr string
	code   int
}

// usageError is bad command-line input, with the message to print.
type usageError string

func (e usageError) Error() string { return string(e) }

func usageErrorf(format string, args ...any) error {
	return usageError(fmt.Sprintf(format, args...))
}

// request is the parsed command line. A nil count, from or to means the option was not given.
type request struct {
	kind   string
	seed   string
	count  *int
	format testdata.Format
	from   *testdata.Date
	to     *testdata.Date
}

// Main runs the CLI on args (without the program name), prints to stdout and stderr, and
// returns the exit status: 0 on success, 2 on bad input, 1 when stdout cannot be written.
func Main(args []string, stdout, stderr io.Writer) int {
	return emit(run(args), stdout, stderr)
}

// emit prints o and returns the exit status: o.code, or 1 when stdout cannot be written.
// stderr gets the message with surrounding space trimmed and one newline.
func emit(o outcome, stdout, stderr io.Writer) int {
	if o.stdout != "" {
		if _, err := io.WriteString(stdout, o.stdout); err != nil {
			return 1
		}
	}
	if o.stderr != "" {
		io.WriteString(stderr, strings.TrimSpace(o.stderr)+"\n")
	}
	return o.code
}

// run runs the CLI on args (without the program name).
func run(args []string) outcome {
	if len(args) == 0 {
		return outcome{stderr: "testdata: missing kind\n\n" + usage, code: 2}
	}
	for _, a := range args {
		switch a {
		case "-h", "--help", "help":
			return outcome{stdout: usage}
		case "--version":
			return outcome{stdout: "testdata " + version + "\n"}
		}
	}
	out, err := generate(args)
	if err != nil {
		return outcome{stderr: "testdata: " + err.Error() + "\nRun 'testdata --help' for usage.\n", code: 2}
	}
	return outcome{stdout: out}
}

func generate(args []string) (string, error) {
	req, err := parse(args)
	if err != nil {
		return "", err
	}
	isPeople := req.kind == "people"
	count := 1
	if isPeople {
		count = 10
	}
	if req.count != nil {
		count = *req.count
	}
	asList := isPeople || req.count != nil
	r := testdata.FromSeed(req.seed)
	records := make([]testdata.Record, 0, count)

	if isPeople || req.kind == "person" {
		var options testdata.PersonOptions
		if req.from != nil {
			options.BirthFrom = *req.from
		}
		if req.to != nil {
			options.BirthTo = *req.to
		}
		if err := checkRange(options.BirthRange()); err != nil {
			return "", err
		}
		for i := 0; i < count; i++ {
			records = append(records, r.Person(options).Record())
		}
		return testdata.Render(records, req.format, asList), nil
	}

	from, to := testdata.Date{Year: 2000, Month: 1, Day: 1}, testdata.Date{Year: 2026, Month: 12, Day: 31}
	if req.from != nil {
		from = *req.from
	}
	if req.to != nil {
		to = *req.to
	}
	if req.kind == "date" {
		if err := checkRange(from, to); err != nil {
			return "", err
		}
	} else if req.from != nil || req.to != nil {
		return "", usageError("--from and --to apply only to date, person and people")
	}

	field := strings.ReplaceAll(req.kind, "-", "_")
	for i := 0; i < count; i++ {
		var value string
		switch req.kind {
		case "first-name":
			value = r.FirstName()
		case "last-name":
			value = r.LastName()
		case "name":
			value = r.FullName()
		case "email":
			value = r.Email()
		case "phone":
			value = r.Phone()
		case "street":
			value = r.Street()
		case "city":
			value = r.City()
		case "state":
			value = r.State()
		case "postal-code":
			value = r.PostalCode()
		case "address":
			value = r.Address().String()
		case "company":
			value = r.Company()
		default:
			value = r.Date(from, to).String()
		}
		records = append(records, testdata.SingleRecord(field, value))
	}
	return testdata.Render(records, req.format, asList), nil
}

func checkRange(from, to testdata.Date) error {
	if from.Days() > to.Days() {
		return usageErrorf("--from %s is after --to %s", from, to)
	}
	return nil
}

func isKind(s string) bool {
	for _, k := range kinds {
		if s == k {
			return true
		}
	}
	return false
}

// splitFlag splits "--flag=value" into the flag and its value; "--flag" and "-x" have none.
func splitFlag(arg string) (name string, value string, hasValue bool) {
	if !strings.HasPrefix(arg, "--") {
		return arg, "", false
	}
	return strings.Cut(arg, "=")
}

// parseCount reads a whole number the way the Blood CLI does: an optional "+", then ASCII
// digits, with no overflow.
func parseCount(s string) (uint64, bool) {
	digits := strings.TrimPrefix(s, "+")
	if digits == "" || digits[0] < '0' || digits[0] > '9' {
		return 0, false
	}
	n, err := strconv.ParseUint(digits, 10, 64)
	return n, err == nil
}

func parse(args []string) (request, error) {
	req := request{seed: "0", format: testdata.Text}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") {
			if req.kind != "" {
				return req, usageErrorf("unexpected argument '%s'", arg)
			}
			if !isKind(arg) {
				return req, usageErrorf("unknown kind '%s'", arg)
			}
			req.kind = arg
			continue
		}
		name, value, hasValue := splitFlag(arg)
		if name == "--json" {
			if hasValue {
				return req, usageError("--json takes no value")
			}
			req.format = testdata.JSON
			continue
		}
		switch name {
		case "--seed", "--count", "--format", "--from", "--to":
		default:
			return req, usageErrorf("unknown option '%s'", name)
		}
		if !hasValue {
			if i+1 >= len(args) {
				return req, usageErrorf("%s needs a value", name)
			}
			i++
			value = args[i]
		}
		switch name {
		case "--seed":
			if value == "" {
				return req, usageError("--seed must not be empty")
			}
			req.seed = value
		case "--count":
			n, ok := parseCount(value)
			if !ok {
				return req, usageErrorf("--count must be a whole number, got '%s'", value)
			}
			if n > maxCount {
				return req, usageErrorf("--count must be at most %d", maxCount)
			}
			c := int(n)
			req.count = &c
		case "--format":
			f, err := testdata.ParseFormat(value)
			if err != nil {
				return req, usageErrorf("--format must be text, json or csv, got '%s'", value)
			}
			req.format = f
		default:
			d, err := testdata.ParseDate(value)
			var de *testdata.DateError
			if errors.As(err, &de) {
				return req, usageErrorf("%s '%s': %s", name, de.Text, de.Reason)
			}
			if name == "--from" {
				req.from = &d
			} else {
				req.to = &d
			}
		}
	}
	if req.kind == "" {
		return req, usageError("missing kind")
	}
	return req, nil
}
