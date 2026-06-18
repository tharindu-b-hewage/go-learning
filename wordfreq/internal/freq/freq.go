package freq

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Counter accumulates word counts. Pointer methods mutate it in place.
type Counter struct {
	counts map[string]int
}

// New returns a ready-tp-use Counter.
func New() *Counter {
	return &Counter{counts: make(map[string]int)}
}

// Add tokenises text and increments counts.
func (c *Counter) Add(text string, minChars int) {
	fields := strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	for _, w := range fields {
		if minChars > 0 && utf8.RuneCountInString(w) < minChars {
			fmt.Printf("dropping %q since it's character count: %d is smaller than %d\n", w, utf8.RuneCountInString(w), minChars)
			continue
		}
		c.counts[strings.ToLower(w)]++
	}
}

// Pair is one word and its count. Exported, comparable, sortable.
type Pair struct {
	Word  string
	Count int
}

// Top returns the n most frequesnt words, ties broken alphabetically.
func (c *Counter) Top(n int) []Pair {
	pairs := make([]Pair, 0, len(c.counts))
	for w, cnt := range c.counts {
		pairs = append(pairs, Pair{w, cnt})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Count != pairs[j].Count {
			return pairs[i].Count > pairs[j].Count
		}
		return pairs[i].Word < pairs[j].Word
	})
	if n > len(pairs) {
		n = len(pairs)
	}
	return pairs[:n]
}
