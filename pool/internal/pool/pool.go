package pool

import (
	"context"
	"sync"
)

// Map applies fn to every input using at most `worker` goroutines.
// Results preserve input order. On the first error it cancels the rest and returns that error; otherwise it returns
// all results.
func Map[T, R any](
	ctx context.Context, inputs []T, workers int, fn func(context.Context, T) (R, error),
) ([]R, error) {
	if workers < 1 {
		workers = 1
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type job struct {
		idx int
		in  T
	}
	jobs := make(chan job)
	results := make([]R, len(inputs))

	var (
		wg       sync.WaitGroup
		once     sync.Once
		firstErr error
	)

	// start a fixed pool: bounded concurrency.
	var sharedTotal int
	sTCh := make(chan int)
	go func() {
		for {
			select {
			case <-ctx.Done():
				cancel()
			case v, _ := <-sTCh:
				sharedTotal += v
			}
		}
	}()

	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				r, err := fn(ctx, j.in)
				if err != nil {
					once.Do(func() { firstErr = err; cancel() })
					return
				}
				results[j.idx] = r
				sTCh <- 1
			}
		}()
	}

feed:
	for i, in := range inputs {
		select {
		case <-ctx.Done():
			break feed
		case jobs <- job{idx: i, in: in}: // feed into the channel. its a blocking operation.
		}
	}
	close(jobs) // all feeded values been consumed at this point. so closing the channel.
	wg.Wait()   // goroutines will complete calculation and call their own w.done.

	if firstErr != nil { // if crashed due to func error, here we print the first error.
		return nil, firstErr
	}
	if err := ctx.Err(); err != nil { // if crashed due to context being closed from outside, that becomes our error.
		return nil, err
	}
	return results, nil // no issue. return nil. see how we dont keep a variable to store nil if avilable and not blindly returning that var assumin that be nil like in java? because Go lang error has a type+value and nil require both be nil, but rhough method signatire we assign the type so error may nevet be nil and can cause a logic error.
}
