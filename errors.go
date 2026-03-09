package merkletree

import "errors"

var (
	ErrEmptyValues  = errors.New("cannot build tree with no values")
	ErrEmptyLeaf    = errors.New("content value cannot be empty")
	ErrTreeNotBuilt = errors.New("tree not built yet")
	ErrEmptyContent = errors.New("content cannot be empty")
	ErrNotFound     = errors.New("content not found in tree")
	ErrNilProof     = errors.New("proof cannot be nil")
	ErrEmptyRoot    = errors.New("trusted root cannot be empty")
)
