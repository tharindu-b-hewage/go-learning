package utils

import (
	"maps"
	"slices"
)

// GroupAnagrams collects anagrams in a given set of words, group them, and return.
func GroupAnagrams(words []string) [][]string {
	groups := make(map[string][]string)
	for _, word := range words {
		key := sort(word)
		groups[key] = append(groups[key], word)
	}
	return slices.Collect(maps.Values(groups))
}

func sort(s string) string {
	r := []rune(s)
	slices.Sort(r)
	return string(r)
}
