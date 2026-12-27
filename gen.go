package testdata

import (
	"fmt"
	"strconv"
)

// Each generator draws from r in a fixed order, so the same seed and the same calls give the
// same results. Locale: US English names and US-style addresses only.

// Address is a street address in US format.
type Address struct {
	// Street is the house number and street, such as "482 Maple Ave".
	Street string
	City   string
	// State is the USPS two-letter state code.
	State string
	// PostalCode is a five-digit ZIP-style code.
	PostalCode string
}

// String returns the address on one line: "482 Maple Ave, Cedarbrook, OR 97123".
func (a Address) String() string {
	return a.Street + ", " + a.City + ", " + a.State + " " + a.PostalCode
}

// Person is a generated person with contact details and a date of birth.
type Person struct {
	FirstName string
	LastName  string
	Email     string
	Phone     string
	Address   Address
	BirthDate Date
}

// PersonOptions sets the range a person's date of birth is drawn from. A zero BirthFrom
// means 1950-01-01 and a zero BirthTo means 2005-12-31.
type PersonOptions struct {
	BirthFrom Date
	BirthTo   Date
}

var (
	defaultBirthFrom = Date{1950, 1, 1}
	defaultBirthTo   = Date{2005, 12, 31}
)

// FirstName returns a given name.
func (r *Rng) FirstName() string {
	return r.Pick(firstNames)
}

// LastName returns a family name.
func (r *Rng) LastName() string {
	return r.Pick(lastNames)
}

// FullName returns a given name and a family name, separated by a space.
func (r *Rng) FullName() string {
	first := r.FirstName()
	last := r.LastName()
	return first + " " + last
}

// Email returns an email address at example.com, example.org or example.net, for a random
// name.
func (r *Rng) Email() string {
	first := r.FirstName()
	last := r.LastName()
	return r.EmailFor(first, last)
}

// EmailFor returns an email address for the given name, at a reserved example domain. The
// local part is the lowercased name with anything but ASCII letters and digits dropped, in
// one of a few shapes ("ana.lee", "ana_lee42", "alee").
func (r *Rng) EmailFor(first, last string) string {
	f := localPart(first)
	l := localPart(last)
	domain := r.Pick(emailDomains)
	var user string
	switch r.Below(4) {
	case 0:
		user = f + "." + l
	case 1:
		user = f + "_" + l + strconv.FormatUint(r.Between(1, 99), 10)
	case 2:
		user = f[:1] + l
	default:
		user = f + "." + l + strconv.FormatUint(r.Between(1, 999), 10)
	}
	return user + "@" + domain
}

// Phone returns a phone number in the 555-0100 to 555-0199 range, which the North American
// Numbering Plan reserves for fiction, so it never rings a real line. Format: "(AAA) 555-01NN".
func (r *Rng) Phone() string {
	// Area codes: first digit 2-9, and never N11 (service codes such as 911).
	area := r.Between(200, 999)
	if area%100 == 11 {
		area++
	}
	line := r.Below(100)
	return fmt.Sprintf("(%d) 555-01%02d", area, line)
}

// Street returns a house number and street, such as "482 Maple Ave".
func (r *Rng) Street() string {
	number := r.Between(1, 9999)
	name := r.Pick(streetNames)
	suffix := r.Pick(streetSuffixes)
	return strconv.FormatUint(number, 10) + " " + name + " " + suffix
}

// City returns a made-up city name, such as "Cedarbrook".
func (r *Rng) City() string {
	a := r.Pick(cityPrefixes)
	b := r.Pick(citySuffixes)
	return a + b
}

// State returns a USPS two-letter state code.
func (r *Rng) State() string {
	return r.Pick(states)
}

// PostalCode returns a five-digit ZIP-style postal code from 01001 to 99950.
func (r *Rng) PostalCode() string {
	return fmt.Sprintf("%05d", r.Between(1001, 99950))
}

// Address returns a full US-style address.
func (r *Rng) Address() Address {
	street := r.Street()
	city := r.City()
	state := r.State()
	postal := r.PostalCode()
	return Address{Street: street, City: city, State: state, PostalCode: postal}
}

// Company returns a made-up company name, such as "Cobalt Robotics LLC" or
// "Chen, Patel & Ross".
func (r *Rng) Company() string {
	switch r.Below(3) {
	case 0:
		word := r.Pick(companyWords)
		industry := r.Pick(companyIndustries)
		suffix := r.Pick(companySuffixes)
		return word + " " + industry + " " + suffix
	case 1:
		word := r.Pick(companyWords)
		industry := r.Pick(companyIndustries)
		return word + " " + industry
	default:
		a := r.LastName()
		b := r.LastName()
		c := r.LastName()
		return a + ", " + b + " & " + c
	}
}

// Person returns a person whose email matches their name. It panics when the birth date
// range in options is reversed.
func (r *Rng) Person(options PersonOptions) Person {
	from, to := options.BirthRange()
	first := r.FirstName()
	last := r.LastName()
	email := r.EmailFor(first, last)
	phone := r.Phone()
	address := r.Address()
	birth := r.Date(from, to)
	return Person{FirstName: first, LastName: last, Email: email, Phone: phone, Address: address, BirthDate: birth}
}

// People returns count people drawn in order from one generator seeded with seed (see
// FromSeed), so the first person equals FromSeed(seed).Person(options).
func People(seed string, count int, options PersonOptions) []Person {
	r := FromSeed(seed)
	out := make([]Person, 0, max(count, 0))
	for i := 0; i < count; i++ {
		out = append(out, r.Person(options))
	}
	return out
}

// BirthRange returns the inclusive birth date range, with the defaults filled in.
func (o PersonOptions) BirthRange() (from, to Date) {
	from, to = o.BirthFrom, o.BirthTo
	if from == (Date{}) {
		from = defaultBirthFrom
	}
	if to == (Date{}) {
		to = defaultBirthTo
	}
	return from, to
}

// localPart returns s lowercased, keeping only ASCII letters and digits, or "user" when
// nothing is left.
func localPart(s string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		return "user"
	}
	return string(out)
}
