package kvstore

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("kvstore: key not found")

// Store is a thread-safe string key-value store.
type Store[V any] interface {
	// Set stores value under key, replacing any existing value.
	Set(key string, value V)

	// SetWithTTL stores value under key; after ttl elapses the key
	// is treated absent. A non-positive ttl behaves like Set.
	SetWithTTL(key string, value V, ttl time.Duration)

	// Get returns the value for key. It returns ErrNotFound if the key was never set,
	// was expired, or has deleted.
	Get(key string) (V, error)

	// Delete removes the key. Deleting an absent key is not an error.
	Delete(key string)

	// Len reports how many unexpired keys are currently stored.
	Len() int
}
