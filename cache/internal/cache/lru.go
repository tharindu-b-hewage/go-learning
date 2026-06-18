package cache

import "slices"

type LRU[K comparable] struct {
	order []K
}

func NewLRU[K comparable]() *LRU[K] {
	return &LRU[K]{order: make([]K, 0)}
}

func (l *LRU[K]) Record(key K) {
	l.Remove(key)
	l.order = append(l.order, key)
}

func (l *LRU[K]) Evict() (K, bool) {
	var zero K
	if len(l.order) == 0 {
		return zero, false
	}
	victim := l.order[0] // least-recent.
	l.Remove(victim)
	return victim, true
}

func (l *LRU[K]) Remove(key K) {
	if !slices.Contains(l.order, key) {
		return
	}
	keyIdx := slices.Index(l.order, key)
	if keyIdx == (len(l.order) - 1) {
		l.order = l.order[:keyIdx]
		return
	}
	l.order = append(l.order[:keyIdx], l.order[keyIdx+1:]...)
}

var _ Policy[string] = (*LRU[string])(nil)
