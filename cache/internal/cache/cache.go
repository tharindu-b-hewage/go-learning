package cache

// Policy decides which key to evict when the cache is full.
// An interface = the seam where callers plug in behaviour.
type Policy[K comparable] interface {
	Record(key K)
	Evict() (K, bool)
	Remove(key K)
}

// Cache is generic over key (comparable, to be a map key) and value (any).
type Cache[K comparable, V any] struct {
	items  map[K]V
	policy Policy[K]
	cap    int
}

type Option[K comparable, V any] func(*Cache[K, V])

func WithCapacity[K comparable, V any](n int) Option[K, V] {
	return func(c *Cache[K, V]) { c.cap = n }
}

func New[K comparable, V any](p Policy[K], opts ...Option[K, V]) *Cache[K, V] {
	c := &Cache[K, V]{items: make(map[K]V), policy: p, cap: 100}
	for _, o := range opts {
		o(c)
	}
	return c
}

func (c *Cache[K, V]) Put(key K, val V) {
	if _, ok := c.items[key]; !ok && len(c.items) >= c.cap {
		if victim, ok := c.policy.Evict(); ok {
			delete(c.items, victim)
		}
	}
	c.items[key] = val
	c.policy.Record(key)
}

func (c *Cache[K, V]) Get(key K) (V, bool) {
	v, ok := c.items[key]
	if ok {
		c.policy.Record(key)
	}
	return v, ok
}
