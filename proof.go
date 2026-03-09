package merkletree

import "fmt"

type proofElement struct {
	hash    [32]byte
	isRight bool
}

type Proof struct {
	elements []proofElement
}

func (t *tree) GenerateProof(content []byte) (*Proof, error) {
	if t.root == nil {
		return nil, ErrTreeNotBuilt
	}
	if len(content) == 0 {
		return nil, ErrEmptyContent
	}
	value := hashLeaf(content)
	proof := &Proof{}
	exists := genProofRecursively(t.root, value, proof)
	if !exists {
		return nil, ErrNotFound
	}
	return proof, nil
}

func genProofRecursively(node *node, value [32]byte, proof *Proof) bool {
	if node == nil {
		return false
	}
	if node.left == nil && node.right == nil && node.value == value {
		return true
	}
	if node.left == nil || node.right == nil {
		return false
	}
	left := genProofRecursively(node.left, value, proof)
	if left {
		proof.elements = append(proof.elements, proofElement{hash: node.right.value, isRight: true})
		return true
	}
	right := genProofRecursively(node.right, value, proof)
	if right {
		proof.elements = append(proof.elements, proofElement{hash: node.left.value, isRight: false})
		return true
	}
	return false
}

func VerifyProof(content []byte, trustedRoot string, proof *Proof) (bool, error) {
	if proof == nil {
		return false, ErrNilProof
	}
	if len(content) == 0 {
		return false, ErrEmptyContent
	}
	if trustedRoot == "" {
		return false, ErrEmptyRoot
	}
	curr := hashLeaf(content)
	for _, p := range proof.elements {
		if p.isRight {
			curr = hashInternal(curr, p.hash)
		} else {
			curr = hashInternal(p.hash, curr)
		}
	}
	return fmt.Sprintf("%x", curr) == trustedRoot, nil
}
