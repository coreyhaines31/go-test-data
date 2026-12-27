package testdata

import (
	"errors"
	"testing"
)

func mustDate(t *testing.T, s string) Date {
	t.Helper()
	d, err := ParseDate(s)
	if err != nil {
		t.Fatalf("ParseDate(%q): %v", s, err)
	}
	return d
}

func TestDatesConvertToAndFromDayNumbers(t *testing.T) {
	// Expected day numbers computed independently with Python's datetime.
	cases := []struct {
		date string
		days int64
	}{
		{"1970-01-01", 0},
		{"1969-12-31", -1},
		{"0001-01-01", -719162},
		{"2000-02-29", 11016},
		{"2026-12-31", 20818},
		{"9999-12-31", 2932896},
	}
	for _, c := range cases {
		if got := mustDate(t, c.date).Days(); got != c.days {
			t.Errorf("%s.Days() = %d, want %d", c.date, got, c.days)
		}
		if got := DateFromDays(c.days).String(); got != c.date {
			t.Errorf("DateFromDays(%d) = %s, want %s", c.days, got, c.date)
		}
	}
}

func TestEveryDayFrom1899To2101RoundTrips(t *testing.T) {
	start := mustDate(t, "1899-12-01").Days()
	end := mustDate(t, "2101-01-31").Days()
	prev := DateFromDays(start)
	for n := start + 1; n <= end; n++ {
		d := DateFromDays(n)
		if d.Days() != n {
			t.Fatalf("day %d round-trips to %d", n, d.Days())
		}
		if len(d.String()) != 10 {
			t.Fatalf("%v is not 10 characters", d)
		}
		nextDay := prev.Day+1 == d.Day && prev.Month == d.Month
		nextMonth := d.Day == 1 && prev.Day == DaysInMonth(prev.Year, prev.Month)
		if !nextDay && !nextMonth {
			t.Fatalf("%v does not follow %v", d, prev)
		}
		prev = d
	}
}

func TestLeapYearsFollowTheGregorianRule(t *testing.T) {
	for year, want := range map[int]bool{2000: true, 2024: true, 1900: false, 2026: false} {
		if IsLeapYear(year) != want {
			t.Errorf("IsLeapYear(%d) = %v", year, !want)
		}
	}
	if _, err := ParseDate("2024-02-29"); err != nil {
		t.Errorf("2024-02-29: %v", err)
	}
	for _, s := range []string{"2023-02-29", "1900-02-29"} {
		if _, err := ParseDate(s); err == nil {
			t.Errorf("%s parsed", s)
		}
	}
}

func TestBadDateTextIsRefused(t *testing.T) {
	cases := map[string]string{
		"":            "expected YYYY-MM-DD",
		"2020-1-01":   "expected YYYY-MM-DD",
		"2020/01/01":  "expected YYYY-MM-DD",
		"2020-13-01":  "month must be 01 to 12",
		"2020-00-10":  "month must be 01 to 12",
		"2020-04-31":  "day is out of range for the month",
		"2020-04-00":  "day is out of range for the month",
		"0000-01-01":  "year must be 1 to 9999",
		"20a0-01-01":  "expected YYYY-MM-DD",
		"2020-01-01x": "expected YYYY-MM-DD",
		" 2020-01-0":  "expected YYYY-MM-DD",
		"2020-01-0é":  "expected YYYY-MM-DD",
	}
	for s, reason := range cases {
		_, err := ParseDate(s)
		var de *DateError
		if !errors.As(err, &de) {
			t.Errorf("ParseDate(%q) error = %v, want a *DateError", s, err)
			continue
		}
		if de.Reason != reason || de.Text != s {
			t.Errorf("ParseDate(%q) = %+v, want reason %q", s, de, reason)
		}
	}
	if _, err := NewDate(2020, 2, 30); err == nil || err.Error() != "bad date '2020-02-30': day is out of range for the month" {
		t.Errorf("NewDate(2020, 2, 30) error = %v", err)
	}
}

func TestDateStaysInRangeAndReachesBothEnds(t *testing.T) {
	from := mustDate(t, "2024-02-27")
	to := mustDate(t, "2024-03-02")
	r := FromU64(3)
	sawFrom, sawTo := false, false
	for i := 0; i < 500; i++ {
		d := r.Date(from, to)
		if d.Days() < from.Days() || d.Days() > to.Days() {
			t.Fatalf("%v is outside %v to %v", d, from, to)
		}
		sawFrom = sawFrom || d == from
		sawTo = sawTo || d == to
	}
	if !sawFrom || !sawTo {
		t.Errorf("never reached an end: from %v to %v", sawFrom, sawTo)
	}
	if one := r.Date(from, from); one != from {
		t.Errorf("Date(from, from) = %v", one)
	}
	leap := mustDate(t, "2024-02-29")
	if d := FromU64(1).Date(leap, leap); d.String() != "2024-02-29" {
		t.Errorf("Date(leap, leap) = %v", d)
	}
}
