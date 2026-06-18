package cache

// FIFO evicts the oldest-inserted key.
type FIFO[K comparable] struct {
	order []K
	seen  map[K]bool
}

func NewFIFO[K comparable]() *FIFO[K] {
	return &FIFO[K]{seen: make(map[K]bool)}
}

func (f *FIFO[K]) Record(key K) {
	if !f.seen[key] {
		f.seen[key] = true
		f.order = append(f.order, key)
	}
}

func (f *FIFO[K]) Evict() (K, bool) {
	var zero K
	if len(f.order) == 0 {
		return zero, false
	}
	victim := f.order[0]
	f.order = f.order[1:]
	delete(f.seen, victim)
	return victim, true
}

func (f *FIFO[K]) Remove(key K) {
	delete(f.seen, key)
}

// Compile-time check that *FIFO[string] satisfies Policy[string].
var _ Policy[string] = (*FIFO[string])(nil)
