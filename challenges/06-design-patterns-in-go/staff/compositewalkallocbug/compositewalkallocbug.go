// Package compositewalkallocbug — Gopher Workplace challenge.
package compositewalkallocbug

import "strings"

// Node is one entry of the tree.
type Node interface {
	Name() string
}

// File is a leaf.
type File struct {
	FileName string
	Bytes    int
}

// Name implements Node.
func (f *File) Name() string { return f.FileName }

// Dir is a container.
type Dir struct {
	DirName  string
	Children []Node
}

// Name implements Node.
func (d *Dir) Name() string { return d.DirName }

// NewDir builds a directory.
func NewDir(name string, children ...Node) *Dir {
	return &Dir{DirName: name, Children: children}
}

// Add links child into d.
func (d *Dir) Add(child Node) {
	if child == nil {
		return
	}
	d.Children = append(d.Children, child)
}

// Walk visits every node at or below root in pre-order, handing the visitor the
// node and the chain of directories above it, outermost first. The ancestors
// slice is reused between calls: a visitor that wants to keep it must copy it.
func Walk(root Node, visit func(n Node, ancestors []*Dir)) {
	if root == nil {
		return
	}
	var ancestors []*Dir
	var walk func(n Node)
	walk = func(n Node) {
		visit(n, ancestors)
		d, isDir := n.(*Dir)
		if !isDir {
			return
		}
		ancestors = append(ancestors, d)
		for _, c := range d.Children {
			walk(c)
		}
		ancestors = ancestors[:len(ancestors)-1]
	}
	walk(root)
}

// Count returns the number of nodes at or below root.
func Count(root Node) int {
	n := 0
	Walk(root, func(Node, []*Dir) { n++ })
	return n
}

// CHANGE CODE BELOW THIS LINE

// Paths returns the full slash-separated path of every node at or below root, in
// pre-order.
//
// The walk already knows where it is: the ancestors it hands the visitor are
// exactly the prefix of the node being visited. Producing a path must therefore
// cost what that one path costs. Reconstructing it by searching the tree again —
// once per node — makes the whole operation quadratic in the number of nodes: a
// 16 000-node tree does 250 million node visits to answer a question that needs
// 16 000.
//
// The graded test puts a wall-clock ceiling on a 16 000-node tree and checks that
// doubling the tree does not quadruple the time.
//
// A nil root yields nil.
//
// Examples:
//
//	Paths(NewDir("root", &File{"a", 1}, NewDir("sub", &File{"b", 2})))
//	  => ["root", "root/a", "root/sub", "root/sub/b"]
func Paths(root Node) []string {
	if root == nil {
		return nil
	}

	var out []string
	Walk(root, func(n Node, _ []*Dir) {
		out = append(out, pathTo(root, n))
	})
	return out
}

// pathTo finds target under root and returns its full path.
func pathTo(root Node, target Node) string {
	var found string
	Walk(root, func(n Node, ancestors []*Dir) {
		if n != target {
			return
		}
		segments := make([]string, 0, len(ancestors)+1)
		for _, a := range ancestors {
			segments = append(segments, a.Name())
		}
		segments = append(segments, n.Name())
		found = strings.Join(segments, "/")
	})
	return found
}

// CHANGE CODE ABOVE THIS LINE
