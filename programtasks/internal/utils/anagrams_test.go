package utils

import (
	"slices"
	"testing"
)

func TestGroupAnagrams(t *testing.T) {
	tests := []struct {
		name  string
		words []string
		want  [][]string
	}{
		{"none", []string{"a", "b", "c"}, [][]string{{"a"}, {"b"}, {"c"}}},
		{"valid", []string{"ab", "ba", "cr"}, [][]string{{"ab", "ba"}, {"cr"}}},
		{"valid-inv", []string{"ab", "ba", "cr"}, [][]string{{"ba", "ab"}, {"cr"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GroupAnagrams(tt.words)
			if len(got) != len(tt.want) {
				t.Errorf("got(%v) with %d groups, but want(%v) with %d groups", got, len(got), tt.want, len(tt.want))
				return
			}
			for _, g := range tt.want {
				if !isExist(g, got) {
					t.Errorf("Missing %v in %v", g, got)
					return
				}
			}
		})
	}
}

func isExist(g []string, groups [][]string) bool {
	return slices.ContainsFunc(groups, func(s []string) bool {
		if len(s) != len(g) {
			return false
		}
		for _, w := range g {
			if !slices.Contains(s, w) {
				return false
			}
		}
		return true
	})
}
