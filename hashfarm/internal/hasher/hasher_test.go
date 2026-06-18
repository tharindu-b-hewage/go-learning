package hasher

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func createTestFolder(t *testing.T, isValidDirectory bool) string {
	tmpDir := t.TempDir()
	validF := filepath.Join(tmpDir, "valid.txt")
	if err := os.WriteFile(validF, []byte("hello"), 0644); err != nil {
		t.Fatalf("Unable to write test file: %q", validF)
	}
	emptyF := filepath.Join(tmpDir, "empty.txt")
	if err := os.WriteFile(emptyF, []byte(""), 0644); err != nil {
		t.Fatalf("Unable to write test file: %q", validF)
	}
	if !isValidDirectory {
		_ = filepath.Join(tmpDir, "nonExist.txt")
	}
	return tmpDir
}

func createTestFolders(t *testing.T, files int) string {
	tmpDir := t.TempDir()
	for i := range files {
		path := filepath.Join(tmpDir, strconv.Itoa(i)+".txt")
		if err := os.WriteFile(path, []byte("hello "+strconv.Itoa(i)), 0644); err != nil {
			t.Fatalf("Unable to write test file: %q", path)
		}
	}
	return tmpDir
}

func TestHashDirWorkerPool(t *testing.T) {
	fileCount := int(math.Pow(10, 2))
	folder := createTestFolders(t, fileCount)
	rs, err := HashDir(context.Background(), folder, 8)
	if err != nil {
		t.Fatalf("Unable to hash dir: %q because of error: %v", folder, err)
	}
	if len(rs) != fileCount {
		t.Fatalf("Unexpected number of hash results: %d", len(rs))
	}
}

func TestHashDirWorkerPoolContextCancel(t *testing.T) {
	fileCount := int(math.Pow(10, 1))
	folder := createTestFolders(t, fileCount)
	fmt.Println("Created the test folder: ", folder, "Running the test now...")
	tStart := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond*10)
	defer cancel()
	_, err := HashDir(ctx, folder, 3)
	fmt.Println("Completed the hashing.", "time:", time.Since(tStart))
	if err == nil || !strings.Contains(err.Error(), "failed HashDir due to context error") {
		t.Fatalf("HashDir did not cancel context error, got: %v", err)
	}

}

func TestHashDirValidDirectory(t *testing.T) {
	tests := []struct {
		name             string
		isValidDirectory bool
	}{
		{"valid", true},
	}
	for _, tt := range tests {
		folder := createTestFolder(t, tt.isValidDirectory)

		t.Run(tt.name, func(t *testing.T) {
			rs, err := HashDir(context.Background(), folder, 1)
			if err != nil {
				t.Fatalf("Unable to hash dir: %q because of the error: %v", folder, err)
			}

			if rs[0].Sum != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
				t.Fatalf("Invalid ordered hash for: %q", rs[0].Path)
			}
			if rs[1].Sum != "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824" {
				t.Fatalf("Invalid ordered hash for: %q", rs[1].Path)
			}

		})
	}
}

func TestHashFile(t *testing.T) {

	folder := createTestFolder(t, false)

	tests := []struct {
		name string
		path string
		want string
	}{
		{"valid", filepath.Join(folder, "valid.txt"), "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"},
		{"empty", filepath.Join(folder, "empty.txt"), "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
		{"nonExist", filepath.Join(folder, "nonExist.txt"), ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hs, err := hashFile(tt.path)
			if err != nil {
				if tt.want == "" {
					return
				}
				t.Fatalf("hashFile(%q) with error: %v", tt.path, err)
			}

			if tt.want == "" && err == nil {
				t.Fatalf("For non-existing file, hashFile(%q) returned without error", tt.path)
			}

			if hs != tt.want {
				t.Errorf("hashFile(%q) = %q, want %q", tt.path, hs, tt.want)
			}
		})
	}
}
