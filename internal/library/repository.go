package library

type StorageRepository struct {
	RepositoryName string
	Entries        []EntryMetadata
}

const storageRepositoryFileNameBaseFormat string = "%s"
