package testdata

import (
	"math"
	"testing"
)

func TestSplitMix64MatchesReferenceOutputs(t *testing.T) {
	// Reference values from the SplitMix64 reference implementation (seeds 0 and 1234567).
	cases := []struct {
		seed uint64
		want []uint64
	}{
		{0, []uint64{0xE220A8397B1DCDAF, 0x6E789E6AA1B965F4, 0x06C45D188009454F}},
		{1234567, []uint64{6457827717110365317, 3203168211198807973, 9817491932198370423}},
	}
	for _, c := range cases {
		r := FromU64(c.seed)
		for i, want := range c.want {
			if got := r.NextU64(); got != want {
				t.Errorf("seed %d draw %d = %#x, want %#x", c.seed, i, got, want)
			}
		}
	}
}

func TestTextSeedsHashWithFNV1aAndDigitSeedsAreIntegers(t *testing.T) {
	if got := FNV1a(""); got != 0xCBF29CE484222325 {
		t.Errorf(`FNV1a("") = %#x`, got)
	}
	if got := FNV1a("demo"); got != 0xA5E41B674276D396 {
		t.Errorf(`FNV1a("demo") = %#x`, got)
	}
	same := []struct {
		name string
		a, b *Rng
	}{
		{"digits are integers", FromSeed("42"), FromU64(42)},
		{"text is hashed", FromSeed("demo"), FromText("demo")},
		// A number too large for uint64 falls back to hashing its text.
		{"overflow is text", FromSeed("99999999999999999999"), FromText("99999999999999999999")},
		// "-1" is not all digits, so it is text.
		{"minus is text", FromSeed("-1"), FromText("-1")},
		{"plus is text", FromSeed("+5"), FromText("+5")},
		{"max uint64", FromSeed("18446744073709551615"), FromU64(math.MaxUint64)},
		{"leading zeros", FromSeed("007"), FromU64(7)},
	}
	for _, c := range same {
		if a, b := c.a.NextU64(), c.b.NextU64(); a != b {
			t.Errorf("%s: %#x != %#x", c.name, a, b)
		}
	}
	if FromSeed("42").NextU64() == FromText("42").NextU64() {
		t.Error(`FromSeed("42") hashed its digits as text`)
	}
}

func TestBelowAndBetweenStayInRangeAndReachBothEnds(t *testing.T) {
	r := FromU64(7)
	sawLo, sawHi := false, false
	for i := 0; i < 2000; i++ {
		x := r.Between(3, 9)
		if x < 3 || x > 9 {
			t.Fatalf("Between(3, 9) = %d", x)
		}
		sawLo = sawLo || x == 3
		sawHi = sawHi || x == 9
		if got := r.Below(1); got != 0 {
			t.Fatalf("Below(1) = %d", got)
		}
	}
	if !sawLo || !sawHi {
		t.Errorf("Between(3, 9) never reached an end: lo %v hi %v", sawLo, sawHi)
	}
	// The full range takes one raw draw.
	if got, want := FromU64(1).Between(0, math.MaxUint64), FromU64(1).NextU64(); got != want {
		t.Errorf("Between(0, max) = %#x, want %#x", got, want)
	}
}

func TestBelowRejectsTheBiasedTail(t *testing.T) {
	// For n = 2^63 + 1 the threshold is 2^63 - 1, so a raw draw below it is rejected.
	// Seed 0's first draw is 0xE220... (above), so pick a seed whose first draw is below.
	n := uint64(1)<<63 + 1
	threshold := -n % n
	for seed := uint64(0); seed < 64; seed++ {
		first := FromU64(seed).NextU64()
		if first >= threshold {
			continue
		}
		r := FromU64(seed)
		got := r.Below(n)
		probe := FromU64(seed)
		probe.NextU64()
		var want uint64
		for {
			x := probe.NextU64()
			if x >= threshold {
				want = x % n
				break
			}
		}
		if got != want {
			t.Fatalf("seed %d: Below(%d) = %d, want %d", seed, n, got, want)
		}
		return
	}
	t.Fatal("no seed below 64 had a rejected first draw")
}

func TestBadBoundsPanic(t *testing.T) {
	for name, f := range map[string]func(){
		"Below(0)":       func() { FromU64(1).Below(0) },
		"Between(5, 4)":  func() { FromU64(1).Between(5, 4) },
		"Pick(empty)":    func() { FromU64(1).Pick(nil) },
		"Date(to, from)": func() { FromU64(1).Date(Date{2020, 1, 2}, Date{2020, 1, 1}) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s did not panic", name)
				}
			}()
			f()
		}()
	}
}
