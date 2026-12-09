package library

import (
	"bufio"
	"encoding/binary"
	"errors"
	"hash"
	"io"
	"os"
	"path"
	"unicode/utf8"

	"golang.org/x/crypto/blake2b"
)

type RepositoryEntry struct {
	Timestamp int64
	Hash      [64]byte
	FileSize  int64
}

type StorageRepository struct {
	RepositoryName   string
	MetadataFileHash [64]byte
	Hasher           *hash.Hash
	Entries          []RepositoryEntry
}

// Every storage repository has a metadata file named "Metadata".
const StorageRepositoryFileName string = "Metadata"

// The magic number used to identify the metadata file format.
const metadataFileMagic uint32 = 0x63ef759b

// The version of the metadata file format.
const metadataFileVersion uint8 = 0x01

// Opens an existing storage repository.
// repositoryRootPath is the path to the directory containing the repository's
// `Metadata` file.
//
// A full verification of the entries is only performed upon request, due to the
// expensive nature of that operation.
func OpenStorageRepository(repositoryRootPath string) (*StorageRepository, error) {
	var storageRepository StorageRepository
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
	storageRepository.Entries = make([]RepositoryEntry, numberOfEntries)
	for i := uint32(0); i < numberOfEntries; i++ {
		var entry RepositoryEntry
		err = binary.Read(bufferedRepFile, binary.LittleEndian, &entry)
		if err != nil {
			return nil, err
		}
		storageRepository.Entries[i] = entry
	}
	return &storageRepository, nil
}
