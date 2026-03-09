package merkletree

import (
	"errors"
	"testing"
)

func toBytes(input []string) [][]byte {
	values := make([][]byte, 0, len(input))
	for _, s := range input {
		values = append(values, []byte(s))
	}
	return values
}
func TestBuildValid(t *testing.T) {
	mt := New()
	content := toBytes([]string{"apple", "banana", "pineapple"})
	err := mt.Build(content)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
func TestBuildEmpty(t *testing.T) {
	mt := New()
	err := mt.Build([][]byte{})
	if !errors.Is(err, ErrEmptyValues) {
		t.Fatalf("expected ErrEmptyValues, got %v", err)
	}
}
func TestBuildEmptyLeaf(t *testing.T) {
	mt := New()
	err := mt.Build([][]byte{[]byte("apple"), {}})
	if !errors.Is(err, ErrEmptyLeaf) {
		t.Fatalf("expected ErrEmptyLeaf, got %v", err)
	}
}
func TestGetRoot(t *testing.T) {
	mt := New()
	content := toBytes([]string{"apple", "banana", "pineapple"})
	if err := mt.Build(content); err != nil {
		t.Fatal(err)
	}
	root, err := mt.GetRoot()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if root == "" {
		t.Fatalf("expected non-empty root")
	}
}
func TestGetRootBeforeBuild(t *testing.T) {
	mt := New()
	_, err := mt.GetRoot()
	if !errors.Is(err, ErrTreeNotBuilt) {
		t.Fatalf("expected ErrTreeNotBuilt, got %v", err)
	}
}
func TestBuildDeterministic(t *testing.T) {
	content := toBytes([]string{"apple", "banana", "pineapple"})
	t1, t2 := New(), New()
	if err := t1.Build(content); err != nil {
		t.Fatal(err)
	}
	if err := t2.Build(content); err != nil {
		t.Fatal(err)
	}
	root1, err := t1.GetRoot()
	if err != nil {
		t.Fatal(err)
	}
	root2, err := t2.GetRoot()
	if err != nil {
		t.Fatal(err)
	}
	if root1 != root2 {
		t.Fatalf("expected same root, got %s and %s", root1, root2)
	}
}
func TestGenerateProof(t *testing.T) {
	mt := New()
	content := toBytes([]string{"apple", "banana", "pineapple"})
	if err := mt.Build(content); err != nil {
		t.Fatal(err)
	}
	_, err := mt.GenerateProof([]byte("banana"))
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
func TestGenerateProofBeforeBuild(t *testing.T) {
	mt := New()
	_, err := mt.GenerateProof([]byte("apple"))
	if !errors.Is(err, ErrTreeNotBuilt) {
		t.Fatalf("expected ErrTreeNotBuilt, got %v", err)
	}
}
func TestGenerateProofNotFound(t *testing.T) {
	mt := New()
	content := toBytes([]string{"apple", "banana", "pineapple"})
	if err := mt.Build(content); err != nil {
		t.Fatal(err)
	}
	_, err := mt.GenerateProof([]byte("random"))
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
func TestVerifyProof(t *testing.T) {
	mt := New()
	content := toBytes([]string{"apple", "banana", "pineapple"})
	if err := mt.Build(content); err != nil {
		t.Fatal(err)
	}
	proof, err := mt.GenerateProof([]byte("banana"))
	if err != nil {
		t.Fatal(err)
	}
	root, err := mt.GetRoot()
	if err != nil {
		t.Fatal(err)
	}
	valid, err := VerifyProof([]byte("banana"), root, proof)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !valid {
		t.Fatal("expected proof to be valid")
	}
}
func TestVerifyProofFalseContent(t *testing.T) {
	mt := New()
	content := toBytes([]string{"apple", "banana", "pineapple"})
	if err := mt.Build(content); err != nil {
		t.Fatal(err)
	}
	proof, err := mt.GenerateProof([]byte("banana"))
	if err != nil {
		t.Fatal(err)
	}
	root, err := mt.GetRoot()
	if err != nil {
		t.Fatal(err)
	}
	valid, err := VerifyProof([]byte("pineapple"), root, proof)
	if err != nil {
		t.Fatal(err)
	}
	if valid {
		t.Fatal("expected proof to be invalid")
	}
}
func TestVerifyProofFalseRoot(t *testing.T) {
	mt := New()
	content := toBytes([]string{"apple", "banana", "pineapple"})
	if err := mt.Build(content); err != nil {
		t.Fatal(err)
	}
	proof, err := mt.GenerateProof([]byte("banana"))
	if err != nil {
		t.Fatal(err)
	}
	root := "incorrect_root"
	valid, err := VerifyProof([]byte("banana"), root, proof)
	if err != nil {
		t.Fatal(err)
	}
	if valid {
		t.Fatal("expected proof to be invalid")
	}
}
func TestVerifyProofNil(t *testing.T) {
	_, err := VerifyProof([]byte("banana"), "root", nil)
	if !errors.Is(err, ErrNilProof) {
		t.Fatalf("expected ErrNilProof, got %v", err)
	}
}
