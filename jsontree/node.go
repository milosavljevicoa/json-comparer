// Package jsontree parses JSON into a tree that keeps key order and source
// spelling, and provides formatting, key sorting, folding and navigation.
package jsontree

import (
	"slices"
	"strings"
)

// Kind is the JSON type of a Node.
type Kind int

const (
	Object Kind = iota
	Array
	String
	Number
	Bool
	Null
)

// Node is any JSON value: an object, an array or a scalar.
type Node struct {
	Kind       Kind
	Key        string  // decoded key; meaningful only when the parent is an object
	KeyLiteral string  // exact source text of the key, including quotes
	Literal    string  // exact source text of a scalar; empty for containers
	Children   []*Node // in document order; nil for scalars
}

// SortKeys sorts the keys of every object in the tree, in place.
// Views created before the call are no longer valid.
func SortKeys(n *Node) {
	if n.Kind == Object {
		slices.SortFunc(n.Children, func(a, b *Node) int {
			return strings.Compare(a.Key, b.Key)
		})
	}
	for _, child := range n.Children {
		SortKeys(child)
	}
}

func (n *Node) isContainer() bool {
	return n.Kind == Object || n.Kind == Array
}

func (n *Node) brackets() (opening, closing string) {
	if n.Kind == Object {
		return "{", "}"
	}
	return "[", "]"
}
