package library_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rrbrussell/tree-sinker/internal/library"
)

func TestTheTestsBuild(t *testing.T) {
	t.Log("Tests are building correctly")
}

func TestRepositoryEntryVerifySizeMismatch(t *testing.T) {
	repositoryRoot := t.TempDir()
	entryTimestamp := time.Unix(1704067200, 0).UTC()
	entry := library.RepositoryEntry{
		Timestamp: entryTimestamp.Unix(),
		FileSize:  42,
	}

	dirPath := filepath.Join(repositoryRoot,
		entryTimestamp.Format("2006"), entryTimestamp.Format("01"))
	if err := os.MkdirAll(dirPath, 0o755); err != nil {
		t.Fatal(err)
	}
	tempEntry := library.PackerEntry{
		RepositoryName: filepath.Base(repositoryRoot),
		Timestamp:      entryTimestamp,
		Size:           entry.FileSize,
	}
	if err := os.WriteFile(filepath.Join(dirPath, tempEntry.SquashfsFileName()),
		[]byte("small"), 0o644); err != nil {
		t.Fatal(err)
	}

	valid, err := entry.Verify(repositoryRoot)
	if valid {
		t.Fatal("Verify returned valid for mismatched file size")
	}
	if !errors.Is(err, library.ErrSquashfsFileSizeMismatch) {
		t.Fatalf("Verify error = %v, want ErrSquashfsFileSizeMismatch", err)
	}
}

func TestRepositoryEntryVerifyMissingSquashfs(t *testing.T) {
	entry := library.RepositoryEntry{
		Timestamp: time.Unix(1704067200, 0).UTC().Unix(),
	}

	valid, err := entry.Verify(t.TempDir())
	if valid {
		t.Fatal("Verify returned valid for missing squashfs file")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Verify error = %v, want fs.ErrNotExist", err)
	}
}

func TestStorageRepositoryVerifyReturnsFalseForFailure(t *testing.T) {
	repositoryRoot := t.TempDir()
	repository := library.StorageRepository{
		RepositoryRootPath: repositoryRoot,
		RepositoryName:     filepath.Base(repositoryRoot),
		Entries: []library.RepositoryEntry{{
			Timestamp: time.Unix(1704067200, 0).UTC().Unix(),
		}},
	}

	valid, err := repository.Verify()
	if err != nil {
		t.Fatal(err)
	}
	if valid {
		t.Fatal("Verify returned valid for missing entry files")
	}
}
