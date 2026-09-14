// Package itertreelazybug — Gopher Workplace challenge.
package itertreelazybug

import "iter"

// Node is a binary-search-tree node.
type Node struct {
	Key         int
	Left, Right *Node
}

// Tree is a binary search tree of ints. The zero Tree is empty and ready to use.
type Tree struct {
	root   *Node
	visits int
}

// Insert adds key to the tree. Duplicate keys are ignored.
func (t *Tree) Insert(key int) {
	n := &t.root
	for *n != nil {
		switch {
		case key < (*n).Key:
			n = &(*n).Left
		case key > (*n).Key:
			n = &(*n).Right
		default:
			return
		}
	}
	*n = &Node{Key: key}
}

// Visits reports how many nodes the iterator has touched since the last
// ResetVisits. It counts production, so a consumer that stops early leaves it
// low — a lazy walk over a 4000-node tree that stops on the third key must
// report a handful of visits, not 4000.
func (t *Tree) Visits() int { return t.visits }

// ResetVisits zeroes the visit counter.
func (t *Tree) ResetVisits() { t.visits = 0 }

// All returns an iterator over the keys of the tree, in ascending order.
//
// All is lazy. It walks the tree as the consumer pulls, it visits no node the
// consumer did not ask for, and it returns as soon as yield reports false. Its
// allocation cost is a property of the walk, not of the tree: ranging the first
// few keys of a 4000-node tree must cost the same as ranging the first few keys
// of a 1000-node tree.
//
// Examples:
//
//	for k := range t.All() { ... }        // every key, ascending
//	for k := range t.All() { break }      // one node visited, then stop
func (t *Tree) All() iter.Seq[int] {
	return func(yield func(int) bool) {
		// CHANGE CODE BELOW THIS LINE
		for _, k := range t.inorder(t.root) {
			if !yield(k) {
				return
			}
		}
		// CHANGE CODE ABOVE THIS LINE
	}
}

// inorder returns the keys of the subtree rooted at n in ascending order,
// counting every node it touches.
func (t *Tree) inorder(n *Node) []int {
	if n == nil {
		return nil
	}
	t.visits++
	keys := append(t.inorder(n.Left), n.Key)
	return append(keys, t.inorder(n.Right)...)
}

// FirstAbove returns the smallest key strictly greater than min, and true. It
// stops the iteration as soon as it has an answer.
func (t *Tree) FirstAbove(min int) (int, bool) {
	for k := range t.All() {
		if k > min {
			return k, true
		}
	}
	return 0, false
}
