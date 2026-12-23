package library_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rrbrussell/tree-sinker/internal/library"
	"golang.org/x/crypto/blake2b"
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

func TestCreateStorageRepository(t *testing.T) {
	repositoryRoot := filepath.Join(t.TempDir(), "repository")

	repository, err := library.CreateStorageRepository(repositoryRoot, "test")
	if err != nil {
		t.Fatal(err)
	}
	if repository.RepositoryRootPath != repositoryRoot {
		t.Fatalf("RepositoryRootPath = %q, want %q",
			repository.RepositoryRootPath, repositoryRoot)
	}
	if repository.RepositoryName != "test" {
		t.Fatalf("RepositoryName = %q, want test", repository.RepositoryName)
	}

	metadata, err := os.ReadFile(filepath.Join(repositoryRoot,
		library.StorageRepositoryFileName))
	if err != nil {
		t.Fatal(err)
	}
	if len(metadata) < 64+4+1+2+4 {
		t.Fatalf("Metadata file is too short: %d bytes", len(metadata))
	}

	hasher, err := blake2b.New512(nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hasher.Write(metadata[64:]); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(metadata[:64], hasher.Sum(nil)) {
		t.Fatal("Metadata hash does not cover Metadata contents")
	}

	var magic uint32
	if err := binary.Read(bytes.NewReader(metadata[64:]), binary.LittleEndian,
		&magic); err != nil {
		t.Fatal(err)
	}
	if magic != 0x63ef759b {
		t.Fatalf("Metadata magic = %#x, want %#x", magic, 0x63ef759b)
	}
}

func TestCreateStorageRepositoryErrors(t *testing.T) {
	t.Run("empty repository name", func(t *testing.T) {
		_, err := library.CreateStorageRepository(t.TempDir(), "")
		if !errors.Is(err, library.ErrEmptyRepositoryName) {
			t.Fatalf("CreateStorageRepository error = %v, want ErrEmptyRepositoryName", err)
		}
	})

	t.Run("invalid UTF-8 repository name", func(t *testing.T) {
		_, err := library.CreateStorageRepository(t.TempDir(), string([]byte{0xff}))
		if !errors.Is(err, library.ErrInvalidRepositoryName) {
			t.Fatalf("CreateStorageRepository error = %v, want ErrInvalidRepositoryName", err)
		}
	})

	t.Run("repository name too long", func(t *testing.T) {
		_, err := library.CreateStorageRepository(t.TempDir(),
			string(bytes.Repeat([]byte("a"), int(^uint16(0))+1)))
		if !errors.Is(err, library.ErrRepositoryNameTooLong) {
			t.Fatalf("CreateStorageRepository error = %v, want ErrRepositoryNameTooLong", err)
		}
	})

	t.Run("metadata file already exists", func(t *testing.T) {
		repositoryRoot := t.TempDir()
		metadataPath := filepath.Join(repositoryRoot,
			library.StorageRepositoryFileName)
		if err := os.WriteFile(metadataPath, []byte("existing"), 0o644); err != nil {
			t.Fatal(err)
		}

		_, err := library.CreateStorageRepository(repositoryRoot, "test")
		if !errors.Is(err, library.ErrMetadataFileExists) {
			t.Fatalf("CreateStorageRepository error = %v, want ErrMetadataFileExists", err)
		}
	})
}
