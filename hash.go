package merkletree

import "crypto/sha256"

func hashInternal(a, b [32]byte) [32]byte {
	combined := make([]byte, 0, 1+len(a)+len(b))
	combined = append(combined, 0x01)
	combined = append(combined, a[:]...)
	combined = append(combined, b[:]...)
	return sha256.Sum256(combined)
}

func hashLeaf(content []byte) [32]byte {
	combined := make([]byte, 0, 1+len(content))
	combined = append(combined, 0x00)
	combined = append(combined, content...)
	return sha256.Sum256(combined)
}
