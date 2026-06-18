package kvstore

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestStore(t *testing.T) {

	tests := []struct {
		name string
		in   []string
	}{
		{"set and get", []string{"k1", "v1", "k2", "v2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var store Store[string] = New[string]()

			for i := 0; i < len(tt.in); i += 2 {
				store.Set(tt.in[i], tt.in[i+1])
			}

			// verify if set values are get.
			for i := 0; i < len(tt.in); i += 2 {
				if s, err := store.Get(tt.in[i]); err != nil || s != tt.in[i+1] {
					t.Fatalf("Did not match get values with set values")
				}
			}

			// get missing value.
			if _, err := store.Get("non-existence"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("Did not get not found error for missing key")
			}

			// set overwrites.
			store.Set("k1", "v11")
			if v, err := store.Get("k1"); err != nil || v != "v11" {
				t.Fatalf("Did not get v11")
			}

			// delete removes the key.
			store.Delete("k1")
			if _, err := store.Get("k1"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("Did not get not found error for missing key")
			}

			// deletes non-existing key don't panic.
			store.Delete("k1")
			if _, err := store.Get("k1"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("Did not get not found error for missing key")
			}

			if le := store.Len(); le != 1 {
				t.Fatalf("store size is not expected")
			}
		})
	}
}

func TestStoreTTL(t *testing.T) {

	tests := []struct {
		name string
		in   []string
	}{
		{"set and get", []string{"k1", "v1", "k2", "v2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var store Store[string] = New[string]()

			// Inject time for testing.
			var tNow time.Time
			ms := store.(*MemoryStore[string])
			ms.now = func() time.Time { return tNow }

			store.SetWithTTL("k", "v", time.Minute)
			if _, err := store.Get("k"); errors.Is(err, ErrNotFound) {
				t.Fatalf("Did not get the non-expired value")
			}

			// advance time to expire.
			tNow = tNow.Add(time.Minute + time.Second)
			if _, err := store.Get("k"); !errors.Is(err, ErrNotFound) {
				t.Fatalf("Did not expire the value")
			}
			if store.Len() != 0 {
				t.Fatalf("Expired value did not set the length")
			}
		})
	}
}

func TestStoreConcurrency(t *testing.T) {

	store := New[string]()

	var wg sync.WaitGroup
	for r := 0; r < 50; r++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				key := strconv.Itoa(r) + strconv.Itoa(i)
				val := "val" + key
				store.Set(key, val)
				if v, err := store.Get(key); errors.Is(err, ErrNotFound) || v != val {
					t.Errorf("Did not get stored value")
					return
				}
				store.Delete(key)
				if v, err := store.Get(key); !errors.Is(err, ErrNotFound) || v != "" {
					t.Errorf("Deletion failed")
					return
				}
			}
		}()
	}
	fmt.Println("Waiting for goroutines to finish...")
	wg.Wait()
}

func TestStoreJanitor(t *testing.T) {

	store := NewWithJanitor[string]()
	defer store.Close()

	store.SetWithTTL("k", "v", time.Second)
	time.Sleep(time.Second * 2)

	if store.lenWithExpired() != 0 {
		t.Fatalf("Janitor did not remove expired entry")
	}
}

func TestStoreSortedKeys(t *testing.T) {

	store := NewWithJanitor[string]()
	defer store.Close()

	store.SetWithTTL("k", "v", time.Second*1000)
	store.SetWithTTL("a1", "v1", time.Second*100)
	store.SetWithTTL("b1", "v1", time.Second*10)
	sortedKeys := store.Keys()
	if !slices.Equal(sortedKeys, []string{"b1", "a1", "k"}) {
		t.Fatalf("Sorted keys: %v, did not match with: %v", sortedKeys, []string{"b1", "a1", "k"})
	}
}
