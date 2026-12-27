// Package testdata generates seeded fake test data: names, email addresses, US-style street
// addresses, cities, postal codes, phone numbers, company names, dates, and whole person
// records. The same seed gives the same values on every run and platform.
//
// It makes no network calls and never reads the clock or system randomness. Every generator
// is a method on *Rng and draws from it, so one Rng yields a reproducible stream of values.
// Locale: US English names and US-style addresses only.
//
// The generator is SplitMix64. It is not cryptographic: do not use it for secrets.
package testdata

import "strconv"

// Rng is a deterministic pseudo-random generator: SplitMix64 (Steele, Lea and Flood, 2014).
//
// The whole state is one uint64, and every step is wrapping 64-bit integer arithmetic, so a
// seed gives the same sequence on every run and platform. Use it through a pointer: copying
// an Rng forks the stream and repeats values. An Rng is not safe for concurrent use.
type Rng struct {
	state uint64
}

const (
	goldenGamma = 0x9E3779B97F4A7C15
	fnvOffset   = 0xCBF29CE484222325
	fnvPrime    = 0x100000001B3
)

// FromU64 returns a generator seeded with an integer.
func FromU64(seed uint64) *Rng {
	return &Rng{state: seed}
}

// FromText returns a generator seeded with text: the seed is the 64-bit FNV-1a hash of its
// UTF-8 bytes.
func FromText(seed string) *Rng {
	return &Rng{state: FNV1a(seed)}
}

// FromSeed returns a generator seeded the way the CLI reads --seed: text made only of ASCII
// digits that fits in a uint64 is that integer (so "42" and 42 agree), and anything else,
// including digits that overflow, is hashed as text.
func FromSeed(seed string) *Rng {
	if isDigits(seed) {
		if n, err := strconv.ParseUint(seed, 10, 64); err == nil {
			return FromU64(n)
		}
	}
	return FromText(seed)
}

// NextU64 returns the next 64 random bits.
func (r *Rng) NextU64() uint64 {
	r.state += goldenGamma
	z := r.state
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// Below returns a uniform integer in [0, n), without modulo bias: it draws again when a value
// lands in the short tail of the 64-bit range. It panics when n is 0.
func (r *Rng) Below(n uint64) uint64 {
	if n == 0 {
		panic("testdata: Rng.Below called with n == 0")
	}
	// (2^64 - n) mod n: values below this would favor small results.
	threshold := -n % n
	for {
		if x := r.NextU64(); x >= threshold {
			return x % n
		}
	}
}

// Between returns a uniform integer in [lo, hi]. It panics when lo > hi.
func (r *Rng) Between(lo, hi uint64) uint64 {
	if lo > hi {
		panic("testdata: Rng.Between called with lo > hi")
	}
	span := hi - lo
	if span == ^uint64(0) {
		return r.NextU64()
	}
	return lo + r.Below(span+1)
}

// Pick returns one item of xs, chosen uniformly. It panics when xs is empty.
func (r *Rng) Pick(xs []string) string {
	return xs[r.Below(uint64(len(xs)))]
}

// FNV1a returns the 64-bit FNV-1a hash of the bytes of s.
func FNV1a(s string) uint64 {
	h := uint64(fnvOffset)
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= fnvPrime
	}
	return h
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}
