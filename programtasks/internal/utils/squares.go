package utils

import (
	"context"
	"sync"
)

// SumSquares computes the sum of squares of nums using up to workers goroutines, returning ctx.Err() if
// the context is canceled before completion. Must pass go test -race.
func SumSquares(ctx context.Context, nums []int, workers int) (int, error) {
	if workers < 1 {
		workers = 1
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	jobs := make(chan int)
	results := make(chan int)

	// fan-out: workers.
	wg := sync.WaitGroup{}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(ctx context.Context) {
			defer wg.Done()
			for n := range jobs {
				select {
				case <-ctx.Done():
					return
				case results <- n * n:
				}
			}
		}(ctx)
	}

	// watch over workers.
	go func() {
		defer close(results)
		wg.Wait()
	}()

	// feed jobs.
	go func() {
		defer close(jobs)
		for _, num := range nums {
			select {
			case <-ctx.Done():
				return
			case jobs <- num:
			}
		}
	}()

	// fan-in: results.
	sum := 0
	for r := range results { // range can close either all results sent in, or context error.
		sum += r
	}
	if err := ctx.Err(); ctx != nil {
		return 0, err
	}
	return sum, nil
}
