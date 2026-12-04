package library

type StorageRepository struct {
	RepositoryName string
	Entries        []PackerEntry
}

const storageRepositoryFileNameBaseFormat string = "%s"
