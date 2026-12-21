package library

import (
	"bufio"
	"encoding/binary"
	"errors"
	"hash"
	"io"
	"os"
	"path"
	"slices"
	"unicode/utf8"

	"golang.org/x/crypto/blake2b"
)

type RepositoryEntry struct {
	Timestamp int64
	Hash      [64]byte
	FileSize  int64
}

/* Start RepositoryEntry Functions */

// Compares two RepositoryEntry objects based on their timestamps.
// Returns -1 if x is newer than y, 1 if x is older than y, and 0 if they are
// equal.
func (x RepositoryEntry) Compare(y RepositoryEntry) int {
	if x.Timestamp > y.Timestamp {
		return -1
	}
	if x.Timestamp < y.Timestamp {
		return 1
	}
	return 0
}

// Converts a PackerEntry to a RepositoryEntry.
// entry is the PackerEntry to be converted.
// Returns the corresponding RepositoryEntry.
func FromPackerEntry(entry PackerEntry) RepositoryEntry {
	return RepositoryEntry{
		Timestamp: entry.Timestamp.Unix(),
		Hash:      entry.Hash,
		FileSize:  entry.Size,
	}
}

/* End RepositoryEntry Functions */

type StorageRepository struct {
	RepositoryRootPath string
	RepositoryName     string
	MetadataFileHash   [64]byte
	Hasher             *hash.Hash
	Entries            []RepositoryEntry
}

// Every storage repository has a metadata file named "Metadata".
const StorageRepositoryFileName string = "Metadata"

// The magic number used to identify the metadata file format.
const metadataFileMagic uint32 = 0x63ef759b

// The version of the metadata file format.
const metadataFileVersion uint8 = 0x01

/* Start StorageRepository Functions */

// Adds a new entry to the storage repository.
// entry is the entry to be added to the repository.
// tmpDir is the path to the temporary directory used for intermediate
// storage.
func AddEntry(storageRepository *StorageRepository, entry PackerEntry,
	tmpDir string) error {
	if os.MkdirAll(path.Join(storageRepository.RepositoryRootPath,
		entry.Timestamp.Format("2006"), entry.Timestamp.Format("01")),
		0o755) != nil {
		return errors.New("failed to create storage directory")
	}
	if os.Rename(path.Join(tmpDir, entry.Timestamp.Format("2006"),
		entry.Timestamp.Format("01"), entry.SquashfsFileName()),
		path.Join(storageRepository.RepositoryRootPath,
			entry.Timestamp.Format("2006"), entry.Timestamp.Format("01"),
			entry.SquashfsFileName())) != nil {
		return errors.New("failed to move squashfs file to storage directory")
	}
	if os.Rename(path.Join(tmpDir, entry.Timestamp.Format("2006"),
		entry.Timestamp.Format("01"), entry.HashFileName()),
		path.Join(storageRepository.RepositoryRootPath,
			entry.Timestamp.Format("2006"), entry.Timestamp.Format("01"),
			entry.HashFileName())) != nil {
		return errors.New("failed to move hash file to storage directory")
	}
	tempEntry := FromPackerEntry(entry)
	if storageRepository.Entries == nil {
		storageRepository.Entries = make([]RepositoryEntry, 1)
		storageRepository.Entries[0] = tempEntry
	} else {
		storageRepository.Entries = append(storageRepository.Entries, tempEntry)
		slices.SortStableFunc(storageRepository.Entries, RepositoryEntry.Compare)
	}
	return nil
}

// Opens an existing storage repository.
// repositoryRootPath is the path to the directory containing the repository's
// `Metadata` file.
//
// A full verification of the entries is only performed upon request, due to the
// expensive nature of that operation.
func OpenStorageRepository(repositoryRootPath string) (*StorageRepository, error) {
	var storageRepository StorageRepository
	storageRepository.RepositoryRootPath = repositoryRootPath
	repFile, err := os.Open(path.Join(repositoryRootPath,
		StorageRepositoryFileName))
	if err != nil {
		return nil, err
	}
	defer repFile.Close()
	blake2bHash, err := blake2b.New512(nil)
	if err != nil {
		return nil, err
	}
	storageRepository.Hasher = &blake2bHash
	err = binary.Read(repFile, binary.LittleEndian,
		&storageRepository.MetadataFileHash)
	if err != nil {
		return nil, err
	}
	// io.TeeReader duplicates everything read from repFile to the
	// hasher.
	bufferedRepFile := bufio.NewReader(io.TeeReader(repFile,
		*storageRepository.Hasher))
	var readMagic uint32
	err = binary.Read(bufferedRepFile, binary.LittleEndian, &readMagic)
	if err != nil {
		return nil, err
	}
	if readMagic != metadataFileMagic {
		return nil, errors.New("invalid magic number in metadata file")
	}
	// the magic number is correct.
	// Next, we read the version byte.
	var readVersion uint8
	err = binary.Read(bufferedRepFile, binary.LittleEndian, &readVersion)
	if err != nil {
		return nil, err
	}
	// This is allowable because there is only one file format version.
	// This will need to change if a newer version of the metadata file format
	// is introduced.
	if readVersion != metadataFileVersion {
		return nil, errors.New("invalid metadata file version")
	}
	// the file format version is correct.
	// Time for the repository name. There are two fields to read:
	// 1. The length of the repository name (2 bytes)
	// 2. The repository name itself (a variable length utf-8 string)
	var nameLength uint16
	err = binary.Read(bufferedRepFile, binary.LittleEndian, &nameLength)
	if err != nil {
		return nil, err
	}
	if nameLength == 0 {
		return nil, errors.New("invalid repository name length")
	}
	buffer := make([]byte, nameLength)
	_, err = io.ReadFull(bufferedRepFile, buffer)
	if err != nil {
		return nil, err
	}
	if !utf8.Valid(buffer) {
		return nil, errors.New("Repository names must be valid UTF-8 strings")
	}
	storageRepository.RepositoryName = string(buffer)
	// Now for the entries in the repository.
	var numberOfEntries uint32
	err = binary.Read(bufferedRepFile, binary.LittleEndian, &numberOfEntries)
	if err != nil {
		return nil, err
	}
	if numberOfEntries == 0 {
		storageRepository.Entries = nil
		return &storageRepository, nil
	}
	storageRepository.Entries = make([]RepositoryEntry, numberOfEntries)
	for i := uint32(0); i < numberOfEntries; i++ {
		var entry RepositoryEntry
		err = binary.Read(bufferedRepFile, binary.LittleEndian, &entry)
		if err != nil {
			return nil, err
		}
		storageRepository.Entries = append(storageRepository.Entries[:i], entry)
	}
	return &storageRepository, nil
}

/* End StorageRepository Functions */
