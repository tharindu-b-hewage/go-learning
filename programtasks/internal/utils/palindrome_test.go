package utils

import (
	"slices"
	"strings"
	"testing"
)

func TestUtils(r *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{"Odd Palindrome", "abcba", true},
		{"Even Palindrome", "abccba", true},
		{"Multi-byte characters", "a好cc好f", false},
		{"Multi-byte palindrome", "a好ba好", true},
		{"Regular nt-pali", "tharindds", false},
		{"empty", "", true},
	}
	for _, tt := range tests {
		r.Run(tt.name, func(t *testing.T) {
			got := IsPalindrome(tt.in)
			if got != tt.want {
				t.Errorf("IsPalindrome(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func getPalindromeBenckmarkInput() string {
	var sb strings.Builder
	for i := 0; i < 10^3; i++ {
		sb.WriteRune('a')
	}
	s := sb.String()

	// Build the palindrome.
	m := []byte(s)
	slices.Reverse(m)
	return string(append([]byte(s), m...))
}

func BenchmarkIsPalindrome(b *testing.B) {
	s := getPalindromeBenckmarkInput()
	for i := 0; i < b.N; i++ {
		_ = IsPalindrome(s)
	}
}

func BenchmarkIsPalindromeNoConversion(b *testing.B) {
	s := getPalindromeBenckmarkInput()
	for i := 0; i < b.N; i++ {
		_ = IsPalindromeNoConversion(s)
	}
}
