package hasher

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sort"
	"sync"
)

var logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

// Result describes the outcome for a single file. Exactly one sum and error per-file.
type Result struct {
	Path string `json:"path"`
	Sum  string `json:"sum"`   // lowercase hex-256
	Err  error  `json:"error"` // non-nil if the file cannot be read
}

// HashDir walks root directory, hashing every regular file with `workers`
// concurrent workers. It returns one Result per-file in no specific order.
// It stops early if ctx get canceled.
func HashDir(ctx context.Context, root string, workers int) ([]Result, error) {
	if workers < 1 {
		workers = 1
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	prod := make(chan string)
	rslt := make(chan Result)

	go handlePathIngestion(ctx, root, prod)

	// worker mgt.
	go func() {
		defer close(rslt)
		var wg sync.WaitGroup
		for range workers {
			wg.Add(1)
			go handleWorker(&wg, prod, rslt)
		}
		wg.Wait()
	}()

	// collect and produce results.
	var rs []Result
	for r := range rslt {
		rs = append(rs, r)
	}

	if ctx.Err() != nil {
		return nil, fmt.Errorf("failed HashDir due to context error: %w", ctx.Err())
	}

	sort.Slice(rs, func(i, j int) bool {
		return cmp.Compare(rs[i].Path, rs[j].Path) < 0
	})
	return rs, nil
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		logger.Debug("failed to open the file", "path", path, "err", err)
		return "", fmt.Errorf("failed to open the file: %w", err)
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		logger.Debug("failed to copy from file to the hasher", "err", err)
		return "", fmt.Errorf("failed to hash the file: %w", err)
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}
