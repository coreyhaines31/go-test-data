package testdata

import "fmt"

// Date is a calendar date in the proleptic Gregorian calendar, years 1 through 9999.
// Build one with NewDate, ParseDate or DateFromDays; a Date literal is not checked.
type Date struct {
	Year, Month, Day int
}

// DateError reports text that is not a valid YYYY-MM-DD date, and why.
type DateError struct {
	Text   string
	Reason string
}

func (e *DateError) Error() string {
	return fmt.Sprintf("bad date '%s': %s", e.Text, e.Reason)
}

// IsLeapYear reports whether year is a Gregorian leap year.
func IsLeapYear(year int) bool {
	return (year%4 == 0 && year%100 != 0) || year%400 == 0
}

// DaysInMonth returns the number of days in month (1 to 12) of year.
func DaysInMonth(year, month int) int {
	switch month {
	case 2:
		if IsLeapYear(year) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	default:
		return 31
	}
}

// NewDate returns the date with the given parts, or a *DateError when they do not name a
// real day from year 1 to 9999.
func NewDate(year, month, day int) (Date, error) {
	d := Date{year, month, day}
	switch {
	case year < 1 || year > 9999:
		return Date{}, &DateError{d.String(), "year must be 1 to 9999"}
	case month < 1 || month > 12:
		return Date{}, &DateError{d.String(), "month must be 01 to 12"}
	case day < 1 || day > DaysInMonth(year, month):
		return Date{}, &DateError{d.String(), "day is out of range for the month"}
	}
	return d, nil
}

// ParseDate parses YYYY-MM-DD: exactly four, two and two ASCII digits.
func ParseDate(s string) (Date, error) {
	if len(s) != 10 || s[4] != '-' || s[7] != '-' {
		return Date{}, &DateError{s, "expected YYYY-MM-DD"}
	}
	y, okY := digitsAt(s, 0, 4)
	m, okM := digitsAt(s, 5, 2)
	d, okD := digitsAt(s, 8, 2)
	if !okY || !okM || !okD {
		return Date{}, &DateError{s, "expected YYYY-MM-DD"}
	}
	return NewDate(y, m, d)
}

// String returns the date as YYYY-MM-DD.
func (d Date) String() string {
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

// Days returns the number of days since 1970-01-01 (negative before it), by Howard
// Hinnant's days_from_civil.
func (d Date) Days() int64 {
	y, m := int64(d.Year), int64(d.Month)
	if m <= 2 {
		y--
	}
	// y >= 0 for years 1 to 9999, so the era division needs no negative adjustment.
	era := y / 400
	yoe := y - era*400
	mp := m + 9
	if m > 2 {
		mp = m - 3
	}
	doy := (153*mp+2)/5 + int64(d.Day) - 1
	doe := yoe*365 + yoe/4 - yoe/100 + doy
	return era*146097 + doe - 719468
}

// DateFromDays returns the date days after 1970-01-01, by Howard Hinnant's
// civil_from_days. The caller keeps days within years 1 to 9999.
func DateFromDays(days int64) Date {
	z := days + 719468
	era := z / 146097
	doe := z - era*146097
	yoe := (doe - doe/1460 + doe/36524 - doe/146096) / 365
	doy := doe - (365*yoe + yoe/4 - yoe/100)
	mp := (5*doy + 2) / 153
	day := doy - (153*mp+2)/5 + 1
	month := mp - 9
	if mp < 10 {
		month = mp + 3
	}
	year := yoe + era*400
	if month <= 2 {
		year++
	}
	return Date{int(year), int(month), int(day)}
}

// Date returns a date chosen uniformly from from through to, inclusive. It panics when from
// is after to.
func (r *Rng) Date(from, to Date) Date {
	lo, hi := from.Days(), to.Days()
	if lo > hi {
		panic("testdata: Rng.Date called with from after to")
	}
	return DateFromDays(lo + int64(r.Below(uint64(hi-lo)+1)))
}

// digitsAt returns the number written by the width ASCII digits at s[at:], or false if any
// byte is not a digit.
func digitsAt(s string, at, width int) (int, bool) {
	n := 0
	for i := at; i < at+width; i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}
