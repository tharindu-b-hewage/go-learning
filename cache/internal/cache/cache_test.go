package cache

import "testing"

func TestCacheEvictsFIFO(t *testing.T) {
	c := New[string, int](NewFIFO[string](), WithCapacity[string, int](2))
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3)

	if _, ok := c.Get("a"); ok {
		t.Error("expected \"a\" to be evicted")
	}
	if v, ok := c.Get("c"); !ok || v != 3 {
		t.Errorf("c = %v, %v; want 3, true", v, ok)
	}
}

func TestCacheEvictsLRU(t *testing.T) {
	c := New[string, int](NewLRU[string](), WithCapacity[string, int](2))
	c.Put("a", 1)
	c.Put("b", 2)
	_, _ = c.Get("a")
	c.Put("c", 3)

	if _, ok := c.Get("b"); ok {
		t.Error("expected \"b\" to be evicted")
	}
	if v, ok := c.Get("c"); !ok || v != 3 {
		t.Errorf("c = %v, %v; want 3, true", v, ok)
	}
}
