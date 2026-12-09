package library

// Abuse the type system to create an empty hash of 64 bytes.
func NewEmptyHash() [64]byte {
	return [64]byte{0x0}
}
