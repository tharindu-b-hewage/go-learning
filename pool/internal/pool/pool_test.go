package pool

import (
	"context"
	"errors"
	"testing"
)

func TestMapPreservesOrder(t *testing.T) {
	in := []int{1, 2, 3, 4, 5}
	got, err := Map(context.Background(), in, 3, func(_ context.Context, n int) (int, error) { return n * n, nil })
	if err != nil {
		t.Fatal(err)
	}
	want := []int{1, 4, 9, 16, 25}
	for i := range got {
		if got[i] != want[i] {
			t.Errorf("got[%d=%d, want %d", i, got[i], want[i])
		}
	}
}

func TestMapStopsOnError(t *testing.T) {
	boom := errors.New("boom")
	_, err := Map(context.Background(), []int{1, 2, 3}, 1, func(_ context.Context, n int) (int, error) {
		if n == 2 {
			return 0, boom
		}
		return n, nil
	})
	if !errors.Is(err, boom) {
		t.Fatalf("got %v, want %v", err, boom)
	}
}
