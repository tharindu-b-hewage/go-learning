package kvstore

import (
	"context"
	"log/slog"
	"os"
	"slices"
	"sync"
	"time"
)

var logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

// MemoryStore implements an in-memory Store.
type MemoryStore[V any] struct {
	mp     map[string]ExpirableValue[V]
	rwm    sync.RWMutex
	now    func() time.Time
	ctx    context.Context
	cancel context.CancelFunc
}

// ExpirableValue holds a value that can expire, whereas a zero value of expiring time represents
// a value that will never expire.
type ExpirableValue[V any] struct {
	val V
	exp time.Time // zero value is zero time.
}

// New creates a new store of type MemoryStore.
func New[V any]() *MemoryStore[V] {
	return &MemoryStore[V]{
		mp: make(map[string]ExpirableValue[V]),
		now: func() time.Time {
			return time.Now()
		},
	}
}

func NewWithJanitor[V any]() *MemoryStore[V] {
	ctx, cancel := context.WithCancel(context.Background())
	store := &MemoryStore[V]{
		mp: make(map[string]ExpirableValue[V]),
		now: func() time.Time {
			return time.Now()
		},
		ctx:    ctx,
		cancel: cancel,
	}

	// launch janitor go routine.
	go func(ctx context.Context, store *MemoryStore[V]) {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				store.clean()
			case <-ctx.Done():
				return
			}
		}
	}(store.ctx, store)

	return store
}

// Close must be called to release resources.
func (s *MemoryStore[V]) Close() {
	s.cancel()
}

func (s *MemoryStore[V]) clean() {
	s.rwm.Lock()
	defer s.rwm.Unlock()
	for k, v := range s.mp {
		if s.isExpired(v) {
			delete(s.mp, k)
		}
	}
}

func (s *MemoryStore[V]) set(key string, value V, t time.Time) {
	s.rwm.Lock()
	defer s.rwm.Unlock()
	s.mp[key] = ExpirableValue[V]{value, t}
}

func (s *MemoryStore[V]) Set(key string, value V) {
	s.set(key, value, time.Time{})
}

func (s *MemoryStore[V]) SetWithTTL(key string, value V, ttl time.Duration) {
	s.set(key, value, s.now().Add(ttl))
}

func (s *MemoryStore[V]) Get(key string) (V, error) {
	s.rwm.RLock()
	defer s.rwm.RUnlock()
	v, ok := s.mp[key]
	if !ok {
		logger.Debug("key is missing", "key", key)
		var zero V
		return zero, ErrNotFound
	}
	if s.isExpired(v) {
		logger.Debug("key is expired", "key", key)
		var zero V
		return zero, ErrNotFound
	}
	return v.val, nil
}

func (s *MemoryStore[V]) isExpired(v ExpirableValue[V]) bool {
	return !v.exp.IsZero() && v.exp.Before(s.now())
}

func (s *MemoryStore[V]) Delete(key string) {
	s.rwm.Lock()
	defer s.rwm.Unlock()
	logger.Debug("delete an entry", "key", key)
	delete(s.mp, key)
}

func (s *MemoryStore[V]) Len() int {
	s.rwm.RLock()
	defer s.rwm.RUnlock()
	count := 0
	for k, v := range s.mp {
		if s.isExpired(v) {
			logger.Debug("Omitted expired key", "key", k)
			continue
		}
		count++
	}
	return count
}

func (s *MemoryStore[V]) Keys() []string {
	s.rwm.RLock()
	defer s.rwm.RUnlock()
	var unexpiredKeys []string
	for k, v := range s.mp {
		if !s.isExpired(v) {
			unexpiredKeys = append(unexpiredKeys, k)
		}
	}
	slices.SortFunc(unexpiredKeys, func(a, b string) int {
		return s.mp[a].exp.Compare(s.mp[b].exp)
	})
	return unexpiredKeys
}

func (s *MemoryStore[V]) lenWithExpired() int {
	s.rwm.RLock()
	defer s.rwm.RUnlock()
	count := 0
	for _, _ = range s.mp {
		count++
	}
	return count
}

// Compile time assertion of interface implementation with MemoryStore.
var _ Store[string] = (*MemoryStore[string])(nil)
