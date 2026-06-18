package hasher

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

func handleWorker(wg *sync.WaitGroup, prod <-chan string, rslt chan<- Result) {
	defer wg.Done()
	for path := range prod {
		var r Result
		r.Path = path
		h, err := hashFile(path)
		if err != nil {
			r.Err = err
		} else {
			r.Sum = h
		}
		rslt <- r
	}
}

func handlePathIngestion(ctx context.Context, root string, prod chan<- string) {
	defer close(prod)

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if info, err := os.Stat(path); err != nil || info.IsDir() {
			logger.Debug("skipping directory", "path", path)
			return nil
		}
		// Handle cancellation during mid-path ingestion.
		select {
		case prod <- path:
		case <-ctx.Done():
			return ctx.Err()
		}
		return nil
	})
	if err != nil || ctx.Err() != nil {
		logger.Error("failed to walk the directory", "error", err, "parentContextErr", ctx.Err())
	}
}
