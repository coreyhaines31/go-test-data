package testdata

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func sample(seed string) string {
	r := FromSeed(seed)
	var b strings.Builder
	for i := 0; i < 20; i++ {
		b.WriteString(r.FullName() + "|" + r.Email() + "|" + r.Address().String() + "|" + r.Phone() + "|" + r.Company() + "\n")
	}
	return b.String()
}

func TestSameSeedGivesSameValuesAndDifferentSeedsDiffer(t *testing.T) {
	if sample("42") != sample("42") || sample("demo") != sample("demo") {
		t.Error("the same seed gave different values")
	}
	if sample("42") == sample("43") || sample("42") == sample("demo") {
		t.Error("different seeds gave the same values")
	}
	a := People("7", 5, PersonOptions{})
	if !reflect.DeepEqual(a, People("7", 5, PersonOptions{})) {
		t.Error("People is not reproducible")
	}
	if reflect.DeepEqual(a, People("8", 5, PersonOptions{})) {
		t.Error("People ignores the seed")
	}
}

// The values below were printed by the Blood reference CLI (blood-test-data README).
func TestKnownSeedsMatchTheBloodReference(t *testing.T) {
	want := Person{
		FirstName: "Anna", LastName: "Collins", Email: "anna.collins@example.com",
		Phone:     "(250) 555-0162",
		Address:   Address{Street: "9083 Union Ave", City: "Rockwood", State: "NV", PostalCode: "43699"},
		BirthDate: Date{1962, 1, 11},
	}
	if got := FromSeed("42").Person(PersonOptions{}); got != want {
		t.Errorf("person seed 42 = %+v\nwant %+v", got, want)
	}
	if got := FromSeed("demo").Email(); got != "malik.williams@example.com" {
		t.Errorf("email seed demo = %q", got)
	}
	r := FromSeed("2")
	var companies []string
	for i := 0; i < 4; i++ {
		companies = append(companies, r.Company())
	}
	wantCompanies := []string{"Fern Ventures", "Pine Software Co.", "Perez, Flores & Miller", "Ridge Tools"}
	if !reflect.DeepEqual(companies, wantCompanies) {
		t.Errorf("companies seed 2 = %q", companies)
	}
}

func TestPeopleAreDrawnInSequence(t *testing.T) {
	many := People("42", 3, PersonOptions{})
	if len(many) != 3 {
		t.Fatalf("len = %d", len(many))
	}
	if one := FromSeed("42").Person(PersonOptions{}); many[0] != one {
		t.Errorf("first of People = %+v, want %+v", many[0], one)
	}
	if many[0] == many[1] {
		t.Error("consecutive people are equal")
	}
	if n := len(People("42", 0, PersonOptions{})); n != 0 {
		t.Errorf("People(0) has %d", n)
	}
	if n := len(People("42", -1, PersonOptions{})); n != 0 {
		t.Errorf("People(-1) has %d", n)
	}
}

func TestEmailsUseOnlyReservedDomainsAndMatchThePerson(t *testing.T) {
	r := FromU64(11)
	for i := 0; i < 500; i++ {
		e := r.Email()
		if !strings.HasSuffix(e, "@example.com") && !strings.HasSuffix(e, "@example.org") && !strings.HasSuffix(e, "@example.net") {
			t.Fatalf("%q is not at a reserved domain", e)
		}
		if strings.ContainsAny(e, " '") || strings.HasPrefix(e, "@") || strings.HasPrefix(e, ".") {
			t.Fatalf("%q has a bad local part", e)
		}
	}
	if o := r.EmailFor("Liam", "O'Connor"); !strings.Contains(o, "oconnor") {
		t.Errorf("EmailFor(Liam, O'Connor) = %q", o)
	}
	if o := r.EmailFor("", "!!"); !strings.Contains(o, "user") {
		t.Errorf("EmailFor of empty names = %q", o)
	}
	for _, p := range People("emails", 50, PersonOptions{}) {
		local := strings.ReplaceAll(strings.ToLower(p.LastName), "'", "")
		if !strings.Contains(p.Email, local) {
			t.Errorf("%q does not contain %q", p.Email, local)
		}
	}
}

func TestPhoneNumbersStayInTheFictionalRange(t *testing.T) {
	r := FromU64(5)
	for i := 0; i < 500; i++ {
		p := r.Phone()
		if len(p) != 14 || p[0] != '(' || p[4] != ')' || p[5:12] != " 555-01" || p[1] < '2' || p[2:4] == "11" {
			t.Fatalf("bad phone %q", p)
		}
	}
}

func TestAddressesHaveTheExpectedShape(t *testing.T) {
	r := FromU64(9)
	for i := 0; i < 300; i++ {
		a := r.Address()
		n, err := strconv.ParseUint(a.PostalCode, 10, 64)
		if len(a.PostalCode) != 5 || err != nil || n < 1001 || n > 99950 {
			t.Fatalf("bad postal code %q", a.PostalCode)
		}
		if len(a.State) != 2 || !strings.Contains(a.Street, " ") || a.City == "" {
			t.Fatalf("bad address %+v", a)
		}
	}
}

func TestBirthDatesRespectTheRequestedRange(t *testing.T) {
	options := PersonOptions{BirthFrom: mustDate(t, "1990-06-01"), BirthTo: mustDate(t, "1990-06-03")}
	for _, p := range People("dob", 200, options) {
		if s := p.BirthDate.String(); s != "1990-06-01" && s != "1990-06-02" && s != "1990-06-03" {
			t.Fatalf("birth date %s is out of range", s)
		}
	}
	from, to := PersonOptions{}.BirthRange()
	if from.String() != "1950-01-01" || to.String() != "2005-12-31" {
		t.Errorf("default birth range = %v to %v", from, to)
	}
	// Only the zero end takes its default.
	from, to = PersonOptions{BirthTo: mustDate(t, "1960-01-01")}.BirthRange()
	if from.String() != "1950-01-01" || to.String() != "1960-01-01" {
		t.Errorf("half-set birth range = %v to %v", from, to)
	}
}

func TestSomeCompanyNamesContainCommas(t *testing.T) {
	r := FromU64(2)
	sawComma := false
	for i := 0; i < 100; i++ {
		c := r.Company()
		if c == "" {
			t.Fatal("empty company")
		}
		sawComma = sawComma || strings.Contains(c, ",")
	}
	if !sawComma {
		t.Error("no company name had a comma")
	}
}
