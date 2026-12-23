package library

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"hash"
	"io"
	"io/fs"
	"log"
	"os"
	"path"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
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

// Verify the on disk data for the repository entry.
// Returns true if the data is valid, false otherwise.
//
// This function will consume disk IO and CPU time.
func (x RepositoryEntry) Verify(repository_root string) (bool, error) {
	tStamp := time.Unix(x.Timestamp, 0).UTC()
	repo_name := path.Base(repository_root)
	tempEntry := PackerEntry{RepositoryName: repo_name,
		Timestamp: time.Unix(x.Timestamp, 0).UTC(),
		Size:      x.FileSize,
		Hash:      x.Hash,
	}
	dirPath := path.Join(repository_root, tStamp.Format("2006"),
		tStamp.Format("01"))
	file, err := os.Open(path.Join(dirPath, tempEntry.SquashfsFileName()))
	if err != nil {
		return false, err
	}
	// file will be reused for the hash file verification. It cannot be
	// automatically closed.

	fileInfo, err := file.Stat()
	if err != nil {
		file.Close()
		return false, err
	}
	if fileInfo.Size() != x.FileSize {
		file.Close()
		return false, ErrSquashfsFileSizeMismatch
	}

	hasher, err := blake2b.New512(nil)
	if err != nil {
		file.Close()
		return false, err
	}

	if _, err := io.Copy(hasher, file); err != nil {
		file.Close()
		return false, err
	}
	file.Close()

	calculatedHash := hasher.Sum(nil)
	if !slices.Equal(calculatedHash, x.Hash[:]) {
		return false, ErrSquashfsHashMismatch
	}

	// The squashfs file is good.
	// Next the hash file needs to be verified.

	file, err = os.Open(path.Join(dirPath, tempEntry.HashFileName()))
	if err != nil {
		return false, err
	}

	hashFileInfo, err := file.Stat()
	if err != nil {
		file.Close()
		return false, err
	}
	if hashFileInfo.Size() > 4096 {
		file.Close()
		return false, ErrHashFileTooLarge
	}
	hashFileContents, err := io.ReadAll(file)
	file.Close()
	if err != nil {
		return false, err
	}
	hashFileContents = bytes.TrimSpace(hashFileContents)
	if !slices.Equal([]byte(strings.TrimSpace(tempEntry.HashFileContents())),
		hashFileContents) {
		return false, ErrHashFileContentsMismatch
	}
	return true, nil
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

// Creates a new storage repository and its initial Metadata file.
func CreateStorageRepository(repositoryRootPath string,
	repositoryName string) (*StorageRepository, error) {
	if repositoryName == "" {
		return nil, errors.New("repository name is empty")
	}
	if !utf8.ValidString(repositoryName) {
		return nil, errors.New("repository names must be valid UTF-8 strings")
	}
	if len(repositoryName) > int(^uint16(0)) {
		return nil, errors.New("repository name is too long")
	}

	if err := os.MkdirAll(repositoryRootPath, 0o755); err != nil {
		return nil, err
	}

	metadataPath := path.Join(repositoryRootPath, StorageRepositoryFileName)
	if _, err := os.Lstat(metadataPath); err == nil {
		return nil, errors.New("storage repository metadata file already exists")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}

	var metadata bytes.Buffer
	if err := binary.Write(&metadata, binary.LittleEndian,
		metadataFileMagic); err != nil {
		return nil, err
	}
	if err := metadata.WriteByte(metadataFileVersion); err != nil {
		return nil, err
	}
	if err := binary.Write(&metadata, binary.LittleEndian,
		uint16(len(repositoryName))); err != nil {
		return nil, err
	}
	if _, err := metadata.WriteString(repositoryName); err != nil {
		return nil, err
	}
	if err := binary.Write(&metadata, binary.LittleEndian, uint32(0)); err != nil {
		return nil, err
	}

	hasher, err := blake2b.New512(nil)
	if err != nil {
		return nil, err
	}
	if _, err := hasher.Write(metadata.Bytes()); err != nil {
		return nil, err
	}
	metadataHash := hasher.Sum(nil)

	tempFile, err := os.CreateTemp(repositoryRootPath, ".Metadata-*")
	if err != nil {
		return nil, err
	}
	tempPath := tempFile.Name()
	removeTemp := true
	defer func() {
		if removeTemp {
			os.Remove(tempPath)
		}
	}()

	if _, err := tempFile.Write(metadataHash); err != nil {
		tempFile.Close()
		return nil, err
	}
	if _, err := tempFile.Write(metadata.Bytes()); err != nil {
		tempFile.Close()
		return nil, err
	}
	if err := tempFile.Sync(); err != nil {
		tempFile.Close()
		return nil, err
	}
	if err := tempFile.Close(); err != nil {
		return nil, err
	}
	if err := os.Rename(tempPath, metadataPath); err != nil {
		return nil, err
	}
	removeTemp = false

	repositoryHasher, err := blake2b.New512(nil)
	if err != nil {
		return nil, err
	}
	var storedHash [64]byte
	copy(storedHash[:], metadataHash)
	storageRepository := &StorageRepository{
		RepositoryRootPath: repositoryRootPath,
		RepositoryName:     repositoryName,
		MetadataFileHash:   storedHash,
		Hasher:             &repositoryHasher,
		Entries:            nil,
	}
	return storageRepository, nil
}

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
		storageRepository.Entries[i] = entry
	}
	return &storageRepository, nil
}

// Verify checks that the repository's metadata and entries are consistent
// and valid.
func (x *StorageRepository) Verify() (bool, error) {
	// Check that the repository name is not empty.
	if x.RepositoryName == "" {
		return false, errors.New("repository name is empty")
	}

	semaphore := make(chan int, runtime.GOMAXPROCS(0))
	failures := make(chan failedVerification, len(x.Entries))
	var waitGroup sync.WaitGroup
	for _, entry := range x.Entries {
		waitGroup.Add(1)
		go verifyHelper(x.RepositoryRootPath, entry, semaphore,
			failures, &waitGroup)
	}
	waitGroup.Wait()
	close(failures)
	failed := false
	for t := range failures {
		failed = true
		date := time.Unix(t.Timestamp, 0).UTC().Format(time.DateOnly)
		log.Printf("Entry dated: %s failed verification.\n", date)
		// Why did it fail verification?
		if t.err != nil {
			// There was an error processing the entry's files.
			switch {
			case errors.Is(t.err, fs.ErrNotExist):
				log.Printf("Entry file is missing: %v\n", t.err)
			case errors.Is(t.err, fs.ErrPermission):
				log.Printf("Entry file permission denied: %v\n", t.err)
			case errors.Is(t.err, fs.ErrInvalid):
				log.Printf("Entry file is invalid: %v\n", t.err)
			case errors.Is(t.err, io.EOF):
				log.Printf("Entry file ended unexpectedly: %v\n", t.err)
			case errors.Is(t.err, ErrSquashfsFileSizeMismatch):
				log.Printf("Entry squashfs file size does not match metadata.\n")
			case errors.Is(t.err, ErrSquashfsHashMismatch):
				log.Printf("Entry squashfs file hash does not match metadata.\n")
			case errors.Is(t.err, ErrHashFileTooLarge):
				log.Printf("Entry hash file is too large.\n")
			case errors.Is(t.err, ErrHashFileContentsMismatch):
				log.Printf("Entry hash file contents do not match metadata.\n")
			default:
				log.Printf("Entry verification failed: %v\n", t.err)
			}
		}
	}
	return !failed, nil
}

type failedVerification struct {
	Timestamp int64
	err       error
}

func verifyHelper(repositoryRootPath string, entry RepositoryEntry,
	semaphore chan int, failures chan failedVerification,
	waitGroup *sync.WaitGroup) {
	semaphore <- 1
	ok, err := entry.Verify(repositoryRootPath)
	if !ok || err != nil {
		failures <- failedVerification{
			Timestamp: entry.Timestamp,
			err:       err,
		}
	}
	<-semaphore
	waitGroup.Done()
}

/* End StorageRepository Functions */
