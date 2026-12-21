package library

import (
	"fmt"
	"strings"
	"time"
)

/* Formating strings. */

// The arguments are the repository name and the timestamp formatted as a string.
const entryFileNameBaseFormat string = "%s@%s"
const entryHashFileNameFormat string = "%s.blake2b"

// The arguments are the squashfs file name and then the hash string.
const entryHashFileContentFormat string = "%2s *%1s\n"
const entrySquashfsFileNameFormat string = "%s.squashfs"

// Metadata for an tree-sinker repository entry.
type PackerEntry struct {
	RepositoryName string
	Timestamp      time.Time
	Hash           [64]byte
	Size           int64
}

// Create a new entry with a known repository name.
//
// The timestamp is set to midnight UTC of the current day.
func NewEntry(repositoryName string) *PackerEntry {
	temp_time := time.Now().UTC()
	return &PackerEntry{RepositoryName: repositoryName,
		Timestamp: time.Date(temp_time.Year(), temp_time.Month(),
			temp_time.Day(), 0, 0, 0, 0, time.UTC)}
}

// Comparison function for sorting all entries in a repository.
// This only checks the timestamps because the repository is responsible for
// making sure that only entries from its repository are stored in themselves.
func (m PackerEntry) Compare(other PackerEntry) int {
	return m.Timestamp.Compare(other.Timestamp)
}

// Overload for github.com/google/go-cmp/cmp/Equal
func (m PackerEntry) Equal(other PackerEntry) bool {
	if m.RepositoryName != other.RepositoryName {
		return false
	}
	if m.Timestamp != other.Timestamp {
		return false
	}
	if m.Hash != other.Hash {
		return false
	}
	return m.Size == other.Size
}

func (m *PackerEntry) fileNameBase() string {
	return fmt.Sprintf(entryFileNameBaseFormat, m.RepositoryName,
		m.Timestamp.Format(time.DateOnly))
}

// The bare file name for this entries blake2b checksum.
func (m *PackerEntry) HashFileName() string {
	return fmt.Sprintf(entryHashFileNameFormat, m.fileNameBase())
}

// This contents for this entries hash file
func (m *PackerEntry) HashFileContents() string {
	return fmt.Sprintf(entryHashFileContentFormat,
		m.SquashfsFileName(), m.HashString())
}

// This entries hash in lower case hexadecimal.
func (m *PackerEntry) HashString() string {
	var hexString strings.Builder
	for _, b := range m.Hash {
		fmt.Fprintf(&hexString, "%02x", b)
	}
	return hexString.String()
}

// Sets the externally calculated hash for this entry.
// All hashes are assumed to be 512 bits or 64 bytes long.
//
// The currently expected hash function is BLAKE2b.
func (m *PackerEntry) SetHash(hash []byte) {
	copy(m.Hash[:], hash)
}

// Sets the timestamp for this entry from a integer number of seconds from
// the UNIX Epoch.
//
// All times are in UTC.
func (m *PackerEntry) SetTimestamp(unix_timestamp int64) {
	m.Timestamp = time.Unix(unix_timestamp, 0).UTC()
}

// The bare file name for this entries squashfs data.
func (m *PackerEntry) SquashfsFileName() string {
	return fmt.Sprintf(entrySquashfsFileNameFormat, m.fileNameBase())
}
