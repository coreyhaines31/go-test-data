package testdata

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
)

// TestWordListsMatchBlood pins every word list to the records in blood-test-data's
// testdata/data.blood (commit 54b55b44a588c432fc9523ecc805031ccec20f81). Each digest is the
// SHA-256 of the list's items joined with "\n", computed from the Blood file. Any edit to a
// list changes generated output for every seed, so it must fail here first.
func TestWordListsMatchBlood(t *testing.T) {
	cases := []struct {
		name   string
		list   []string
		count  int
		sha256 string
	}{
		{"FIRST_NAMES", firstNames, 120, "6a7064bc5f14e713c4c0a9d1b5b8ebaf29120789681b988ef353c323e5bcb209"},
		{"LAST_NAMES", lastNames, 106, "d4aaf641e12366ec055d82aaf088a26b1b0efc0892b29007e7698397e3b811da"},
		{"STREET_NAMES", streetNames, 68, "a2f0f8f08ff3025b8e90ed52842c474408257c6ab01c809858a6cbcfb8278452"},
		{"STREET_SUFFIXES", streetSuffixes, 12, "1ac18a3831ce5a847fcca6ce1a0f978b524bcc341d5c07c5f93d285513a27d66"},
		{"CITY_PREFIXES", cityPrefixes, 31, "44d8b67bbd48e2a7d888d97b5ceca56de2321a1a03d76bf730c0c34280506310"},
		{"CITY_SUFFIXES", citySuffixes, 16, "59c02152b3b05cf1d8061b7bf496f5f6f4fe41f281b8b8ce901416d453dbf353"},
		{"STATES", states, 51, "f250378be2fa223c35773069d4d2d94aa6d370aa9e85695be219efdfb4891b2f"},
		{"COMPANY_WORDS", companyWords, 51, "93929101cd10b8ea7ad861052502a330d2d75542e7d468694de01fe0998b1cb4"},
		{"COMPANY_INDUSTRIES", companyIndustries, 22, "5fa8522146dbfbb214817559ceae703b38ba82811901350581ed214a28500102"},
		{"COMPANY_SUFFIXES", companySuffixes, 6, "5e6fa8e62d9e8307a510227b4796c330ca0ad463447fe838efc17636909ced61"},
		{"EMAIL_DOMAINS", emailDomains, 3, "9e57fc92644e689f52effc60ce43cde71524ec5418fcdccb6a5170ea5714d873"},
	}
	for _, c := range cases {
		if len(c.list) != c.count {
			t.Errorf("%s has %d items, want %d", c.name, len(c.list), c.count)
		}
		sum := sha256.Sum256([]byte(strings.Join(c.list, "\n")))
		if got := hex.EncodeToString(sum[:]); got != c.sha256 {
			t.Errorf("%s digest = %s, want %s", c.name, got, c.sha256)
		}
	}
}
