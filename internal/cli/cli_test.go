package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func lines(s string) []string {
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}

func TestHelpAndVersionExit0(t *testing.T) {
	h := run([]string{"--help"})
	if h.code != 0 || !strings.Contains(h.stdout, "Usage: testdata <kind>") || h.stderr != "" {
		t.Errorf("--help = %+v", h)
	}
	if o := run([]string{"person", "-h"}); o.code != 0 || o.stdout != usage {
		t.Errorf("person -h = %+v", o)
	}
	if o := run([]string{"help"}); o.stdout != usage {
		t.Errorf("help = %+v", o)
	}
	// Help wins even where it would be an option's value.
	if o := run([]string{"email", "--seed", "--help"}); o.stdout != usage || o.code != 0 {
		t.Errorf("email --seed --help = %+v", o)
	}
	if o := run([]string{"--version"}); o.stdout != "testdata 0.1.0\n" || o.code != 0 {
		t.Errorf("--version = %+v", o)
	}
}

func TestBadInputExits2WithAMessageOnStderr(t *testing.T) {
	cases := []struct {
		args []string
		says string
	}{
		{nil, "missing kind"},
		{[]string{"--seed", "1"}, "missing kind"},
		{[]string{"robot"}, "unknown kind 'robot'"},
		{[]string{""}, "unknown kind ''"},
		{[]string{"PERSON"}, "unknown kind 'PERSON'"},
		{[]string{"email", "extra"}, "unexpected argument 'extra'"},
		{[]string{"email", "--colour"}, "unknown option '--colour'"},
		{[]string{"email", "-x"}, "unknown option '-x'"},
		{[]string{"email", "--"}, "unknown option '--'"},
		{[]string{"email", "--=x"}, "unknown option '--'"},
		{[]string{"email", "--seed"}, "--seed needs a value"},
		{[]string{"email", "--format"}, "--format needs a value"},
		{[]string{"email", "--seed="}, "--seed must not be empty"},
		{[]string{"email", "--seed", ""}, "--seed must not be empty"},
		{[]string{"people", "--count", "-3"}, "--count must be a whole number, got '-3'"},
		{[]string{"people", "--count", "ten"}, "--count must be a whole number"},
		{[]string{"people", "--count", "+"}, "--count must be a whole number"},
		{[]string{"people", "--count", " 5"}, "--count must be a whole number"},
		{[]string{"people", "--count", "18446744073709551616"}, "--count must be a whole number"},
		{[]string{"people", "--count", "100001"}, "--count must be at most 100000"},
		{[]string{"email", "--format", "xml"}, "--format must be text, json or csv, got 'xml'"},
		{[]string{"date", "--from", "2020-02-30"}, "--from '2020-02-30': day is out of range for the month"},
		{[]string{"date", "--to", "12/31/2026"}, "--to '12/31/2026': expected YYYY-MM-DD"},
		{[]string{"date", "--from", "0000-01-01"}, "year must be 1 to 9999"},
		{[]string{"date", "--from", "2026-01-02", "--to", "2026-01-01"}, "--from 2026-01-02 is after --to 2026-01-01"},
		{[]string{"person", "--from", "2010-01-01", "--to", "2000-01-01"}, "is after"},
		{[]string{"person", "--from", "2010-01-01"}, "--from 2010-01-01 is after --to 2005-12-31"},
		{[]string{"people", "--to", "1949-12-31"}, "--from 1950-01-01 is after --to 1949-12-31"},
		{[]string{"email", "--from", "2020-01-01"}, "--from and --to apply only to date, person and people"},
		{[]string{"email", "--json=yes"}, "--json takes no value"},
	}
	for _, c := range cases {
		o := run(c.args)
		if o.code != 2 || o.stdout != "" || !strings.Contains(o.stderr, c.says) {
			t.Errorf("run(%q) = %+v, want exit 2 saying %q", c.args, o, c.says)
		}
	}
	if o := run([]string{"robot"}); o.stderr != "testdata: unknown kind 'robot'\nRun 'testdata --help' for usage.\n" {
		t.Errorf("error message = %q", o.stderr)
	}
	if o := run(nil); o.stderr != "testdata: missing kind\n\n"+usage {
		t.Errorf("missing kind message = %q", o.stderr)
	}
}

func TestSameSeedPrintsSameOutputAndDifferentSeedsDiffer(t *testing.T) {
	a := run([]string{"people", "--seed", "42", "--count", "5", "--format", "csv"})
	b := run([]string{"people", "--count=5", "--format=csv", "--seed=42"})
	if a.code != 0 || a.stdout != b.stdout {
		t.Errorf("space and = forms differ:\n%s\n%s", a.stdout, b.stdout)
	}
	if c := run([]string{"people", "--seed", "43", "--count", "5", "--format", "csv"}); a.stdout == c.stdout {
		t.Error("seeds 42 and 43 printed the same people")
	}
	demo := run([]string{"email", "--seed", "demo"}).stdout
	if demo != run([]string{"email", "--seed", "demo"}).stdout || demo == run([]string{"email", "--seed", "demo2"}).stdout {
		t.Error("email --seed demo is not stable or ignores the seed")
	}
	// Without --seed the seed is 0.
	if run([]string{"name"}).stdout != run([]string{"name", "--seed", "0"}).stdout {
		t.Error("the default seed is not 0")
	}
	// Only the first "=" splits the option.
	if run([]string{"email", "--seed=a=b"}).stdout != run([]string{"email", "--seed", "a=b"}).stdout {
		t.Error("--seed=a=b did not use the seed a=b")
	}
}

func TestPersonIsTheFirstRecordOfPeople(t *testing.T) {
	one := lines(run([]string{"person", "--seed", "42", "--format", "csv"}).stdout)
	many := lines(run([]string{"people", "--seed", "42", "--count", "3", "--format", "csv"}).stdout)
	if len(one) != 2 || len(many) != 4 || one[0] != many[0] || one[1] != many[1] {
		t.Fatalf("person %q, people %q", one, many)
	}
	if one[0] != "first_name,last_name,full_name,email,phone,street,city,state,postal_code,birth_date" {
		t.Errorf("header = %q", one[0])
	}
}

func TestCountSetsHowManyValuesPrint(t *testing.T) {
	if n := len(strings.Split(run([]string{"people", "--seed", "1"}).stdout, "\n\n")); n != 10 {
		t.Errorf("people prints %d records by default", n)
	}
	if n := len(lines(run([]string{"city", "--count", "7"}).stdout)); n != 7 {
		t.Errorf("city --count 7 printed %d lines", n)
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"city", "--count", "0"}, ""},
		{[]string{"city", "--count", "+0"}, ""},
		{[]string{"city", "--count", "0", "--format", "csv"}, ""},
		{[]string{"city", "--count", "0", "--json"}, "[]\n"},
		{[]string{"people", "--count", "0", "--json"}, "[]\n"},
	} {
		if o := run(c.args); o.stdout != c.want || o.code != 0 {
			t.Errorf("run(%q) = %+v, want %q", c.args, o, c.want)
		}
	}
	if n := len(lines(run([]string{"email", "--count", "3", "--format", "csv"}).stdout)); n != 4 {
		t.Errorf("email csv has %d lines", n)
	}
	if run([]string{"city", "--count", "+007"}).stdout != run([]string{"city", "--count", "7"}).stdout {
		t.Error("--count +007 is not 7")
	}
}

func TestJSONIsAnObjectForOneValueAndAnArrayWithCount(t *testing.T) {
	if one := run([]string{"email", "--seed", "demo", "--json"}).stdout; one != "{\"email\": \"malik.williams@example.com\"}\n" {
		t.Errorf("email --json = %q", one)
	}
	list := run([]string{"postal-code", "--count", "2", "--json"}).stdout
	if !strings.HasPrefix(list, "[\n  {\"postal_code\": ") || !strings.HasSuffix(list, "}\n]\n") {
		t.Errorf("postal-code list = %q", list)
	}
	p := run([]string{"person", "--seed", "42", "--json"}).stdout
	if !strings.HasPrefix(p, "{\"first_name\": ") || !strings.Contains(p, "\"birth_date\": ") {
		t.Errorf("person --json = %q", p)
	}
	if !strings.HasPrefix(run([]string{"people", "--count", "1", "--json"}).stdout, "[\n") {
		t.Error("people --count 1 --json is not an array")
	}
	// The last of --json and --format wins.
	if run([]string{"email", "--json", "--format=text"}).stdout != run([]string{"email"}).stdout {
		t.Error("--format text after --json did not win")
	}
	if run([]string{"email", "--format", "csv", "--json"}).stdout != run([]string{"email", "--json"}).stdout {
		t.Error("--json after --format csv did not win")
	}
}

func TestDateRespectsFromAndTo(t *testing.T) {
	out := run([]string{"date", "--seed", "7", "--count", "200", "--from", "2024-12-30", "--to", "2025-01-01"}).stdout
	for _, l := range lines(out) {
		if l != "2024-12-30" && l != "2024-12-31" && l != "2025-01-01" {
			t.Fatalf("date %q is out of range", l)
		}
	}
	d := strings.TrimSpace(run([]string{"date", "--seed", "7", "--from", "2020-01-01", "--to", "2026-12-31"}).stdout)
	if d < "2020-01-01" || d > "2026-12-31" || len(d) != 10 {
		t.Errorf("date = %q", d)
	}
	rows := lines(run([]string{"people", "--count", "30", "--from", "1999-01-01", "--to", "1999-01-31", "--format", "csv"}).stdout)
	for _, row := range rows[1:] {
		if !strings.Contains(row, ",1999-01-") {
			t.Fatalf("birth date in %q is out of range", row)
		}
	}
}

func TestEveryValueKindPrintsOneLine(t *testing.T) {
	for _, k := range kinds[2:] {
		o := run([]string{k, "--seed", "3"})
		if o.code != 0 || len(lines(o.stdout)) != 1 {
			t.Errorf("%s = %+v", k, o)
		}
		if csv := lines(run([]string{k, "--format", "csv"}).stdout); csv[0] != strings.ReplaceAll(k, "-", "_") {
			t.Errorf("%s csv header = %q", k, csv[0])
		}
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestEmitTrimsStderrAndExits1WhenStdoutFails(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := emit(run(nil), &out, &errOut); code != 2 || out.Len() != 0 || errOut.String() != "testdata: missing kind\n\n"+usage+"\n" {
		t.Errorf("emit missing kind: code %d, stderr %q", code, errOut.String())
	}
	out.Reset()
	if code := emit(run([]string{"--help"}), &out, &errOut); code != 0 || out.String() != usage {
		t.Errorf("emit --help: code %d, stdout %q", code, out.String())
	}
	if code := emit(run([]string{"city"}), failingWriter{}, &errOut); code != 1 {
		t.Errorf("emit to a failing stdout exited %d, want 1", code)
	}
}
