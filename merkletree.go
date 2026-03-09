package merkletree

import (
	"fmt"
	"io"
)

type node struct {
	left  *node
	right *node
	value [32]byte
}

func (n *node) copy() *node {
	return &node{left: n.left, right: n.right, value: n.value}
}

type tree struct {
	root *node
}

type Tree interface {
	Build(values [][]byte) error
	GenerateProof(content []byte) (*Proof, error)
	GetRoot() (string, error)
	Print(w io.Writer) error
}

func New() Tree {
	return &tree{}
}

func (t *tree) Build(values [][]byte) error {
	if len(values) == 0 {
		return ErrEmptyValues
	}
	leaves := make([]*node, 0)
	for _, val := range values {
		if len(val) == 0 {
			return ErrEmptyLeaf
		}
		leaves = append(leaves, &node{value: hashLeaf(val)})
	}
	t.root = buildRecursively(leaves)
	return nil
}

func buildRecursively(nodes []*node) *node {
	if len(nodes)%2 == 1 {
		copyOfLast := nodes[len(nodes)-1].copy()
		nodes = append(nodes, copyOfLast)
	}
	if len(nodes) == 2 {
		value := hashInternal(nodes[0].value, nodes[1].value)
		return &node{left: nodes[0], right: nodes[1], value: value}
	}
	half := len(nodes) / 2
	left := buildRecursively(nodes[0:half])
	right := buildRecursively(nodes[half:])
	value := hashInternal(left.value, right.value)
	return &node{left: left, right: right, value: value}
}

func (t *tree) Print(w io.Writer) error {
	if t.root == nil {
		return ErrTreeNotBuilt
	}
	printRecursively(w, t.root)
	return nil
}

func printRecursively(w io.Writer, node *node) {
	if node == nil {
		return
	}
	if node.left != nil {
		fmt.Fprintf(w, "Left: %x\n", node.left.value)
		fmt.Fprintf(w, "Right: %x\n", node.right.value)
	} else {
		fmt.Fprintln(w, "Input")
	}
	fmt.Fprintf(w, "Value: %x\n", node.value)
	fmt.Fprintln(w, " ")
	printRecursively(w, node.left)
	printRecursively(w, node.right)
}

func (t *tree) GetRoot() (string, error) {
	if t.root == nil {
		return "", ErrTreeNotBuilt
	}
	return fmt.Sprintf("%x", t.root.value), nil
}
