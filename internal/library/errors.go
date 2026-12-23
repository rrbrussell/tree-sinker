package library

import "errors"

var (
	ErrHashFileTooLarge         = errors.New("hash file is too large")
	ErrHashFileContentsMismatch = errors.New("hash file contents do not match expected values")
	ErrSquashfsFileSizeMismatch = errors.New("squashfs file size does not match repository metadata")
	ErrSquashfsHashMismatch     = errors.New("squashfs file hash does not match repository metadata")
	ErrMetadataFileExists       = errors.New("storage repository metadata file already exists")
	ErrEmptyRepositoryName      = errors.New("repository name is empty")
	ErrInvalidRepositoryName    = errors.New("repository names must be valid UTF-8 strings")
	ErrRepositoryNameTooLong    = errors.New("repository name is too long")
)
