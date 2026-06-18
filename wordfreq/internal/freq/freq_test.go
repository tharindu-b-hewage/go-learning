package freq

import (
	"reflect"
	"testing"
)

func TestCounterTop(t *testing.T) {
	tests := []struct {
		name     string
		in       string
		n        int
		minChars int
		want     []Pair
	}{
		{"basic", "a a b", 2, 0, []Pair{{"a", 2}, {"b", 1}}},
		{"tie sorted alpha", "b a", 2, 0, []Pair{{"a", 1}, {"b", 1}}},
		{"case + punctuation", "Go, go! GO.", 1, 0, []Pair{{"go", 3}}},
		{"n exceeds", "x", 5, 0, []Pair{{"x", 1}}},
		{"drop words shorter than given char count", "test test ta test test", 5, 3, []Pair{{"test", 4}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := New()
			c.Add(tt.in, tt.minChars)
			got := c.Top(tt.n)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Top(%d) = %v, want %v", tt.n, got, tt.want)
			}
		})
	}
}
