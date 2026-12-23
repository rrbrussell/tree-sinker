package library

import "errors"

var (
	ErrHashFileTooLarge         = errors.New("hash file is too large")
	ErrHashFileContentsMismatch = errors.New("hash file contents do not match expected values")
	ErrSquashfsFileSizeMismatch = errors.New("squashfs file size does not match repository metadata")
	ErrSquashfsHashMismatch     = errors.New("squashfs file hash does not match repository metadata")
)
