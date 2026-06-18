package main

import (
	"errors"
	"strconv"
	"testing"
)

func FuzzParse(f *testing.F) {
	f.Add("123")
	f.Add("-7")
	f.Fuzz(func(t *testing.T, s string) {
		n, err := Parse(s)
		if err != nil {
			return
		}
		// invariant: a successfully parsed number must round-trip.
		if Format(n) != s {
			t.Errorf("round-trip failed: Parse(%q)=%d, Format=%q", s, n, Format(n))
		}
	})
}

// Parse converts a decimal string to an int.
// Accepts an optional leading '-', requires at least one digit,
// and rejects anything that wouldn't round-trip (leading zeros, '+', spaces).
func Parse(s string) (int, error) {
	if s == "" {
		return 0, errors.New("empty string")
	}

	neg := false
	i := 0
	if s[0] == '-' {
		neg = true
		i = 1
		if len(s) == 1 {
			return 0, errors.New("lone minus sign")
		}
	}

	// reject leading zeros so Format can round-trip: "007" has no valid int form
	if s[i] == '0' && len(s)-i > 1 {
		return 0, errors.New("leading zero")
	}
	// reject "-0": Format(0) is "0", never "-0"
	if neg && s[i] == '0' {
		return 0, errors.New("negative zero")
	}

	n := 0
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, errors.New("invalid character")
		}
		n = n*10 + int(c-'0')
	}

	if neg {
		n = -n
	}
	return n, nil
}

// Format converts an int to its decimal string form.
func Format(n int) string {
	return strconv.Itoa(n)
}
