// Package compositeleafbug — Gopher Workplace challenge.
package compositeleafbug

import "errors"

var (
	// ErrNotAContainer is returned when something is added to a node that
	// cannot hold children.
	ErrNotAContainer = errors.New("compositeleafbug: node cannot hold children")
	// ErrNilChild is returned when a nil node is added.
	ErrNilChild = errors.New("compositeleafbug: child must not be nil")
	// ErrNotFound is returned by Insert when the parent path does not resolve.
	ErrNotFound = errors.New("compositeleafbug: no such node")
)

// Node is one entry of the tree. Leaves and containers share the interface —
// that is the composite pattern — but sharing an interface does not mean sharing
// behaviour: a leaf has to *refuse* the container half rather than pretend.
type Node interface {
	Name() string
	Size() int
	Children() []Node
	Add(child Node) error
}

// Dir is a container node.
type Dir struct {
	DirName  string
	children []Node
}

// NewDir builds a directory with the given name.
func NewDir(name string, children ...Node) *Dir {
	return &Dir{DirName: name, children: children}
}

// Name implements Node.
func (d *Dir) Name() string { return d.DirName }

// Children implements Node.
func (d *Dir) Children() []Node { return d.children }

// Size implements Node: the total size of everything underneath.
func (d *Dir) Size() int {
	total := 0
	for _, c := range d.children {
		total += c.Size()
	}
	return total
}

// Add appends a child to the directory.
func (d *Dir) Add(child Node) error {
	if child == nil {
		return ErrNilChild
	}
	d.children = append(d.children, child)
	return nil
}

// Insert adds child under the node named by path — a slash-separated path
// starting at root's own name. It reports the parent's refusal unchanged, so a
// caller that tries to file something under a leaf learns about it here.
//
// Examples:
//
//	Insert(root, "root/sub", File{"a", 1})    => nil
//	Insert(root, "root/a.txt", File{"b", 2})  => ErrNotAContainer
//	Insert(root, "root/nope", File{"b", 2})   => ErrNotFound
func Insert(root Node, path string, child Node) error {
	parent, ok := find(root, path)
	if !ok {
		return ErrNotFound
	}
	return parent.Add(child)
}

// find resolves a slash-separated path against root.
func find(root Node, path string) (Node, bool) {
	if root == nil {
		return nil, false
	}
	segs := split(path)
	if len(segs) == 0 {
		return root, true
	}
	if segs[0] != root.Name() {
		return nil, false
	}
	cur := root
	for _, seg := range segs[1:] {
		next, ok := child(cur, seg)
		if !ok {
			return nil, false
		}
		cur = next
	}
	return cur, true
}

func child(n Node, name string) (Node, bool) {
	for _, c := range n.Children() {
		if c.Name() == name {
			return c, true
		}
	}
	return nil, false
}

func split(path string) []string {
	var segs []string
	start := -1
	for i, r := range path {
		if r == '/' {
			if start >= 0 {
				segs = append(segs, path[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		segs = append(segs, path[start:])
	}
	return segs
}

// CHANGE CODE BELOW THIS LINE

// File is a leaf node: it has a size of its own and can never hold children.
type File struct {
	FileName string
	Bytes    int
}

// Name implements Node.
func (f *File) Name() string { return f.FileName }

// Size implements Node.
func (f *File) Size() int { return f.Bytes }

// Children implements Node. A leaf has none, ever.
func (f *File) Children() []Node { return nil }

// Add implements Node for a leaf.
//
// A file cannot hold children, and the interface forces it to have the method
// anyway — so the method's job is to say no. Anything else loses the caller's
// data: the child is not stored, `Children()` will never return it, and a caller
// that got a nil error has every reason to believe the tree now contains it.
//
// Examples:
//
//	f.Add(&File{"b", 2})            => ErrNotAContainer
//	len(f.Children())               => 0
//	Insert(root, "root/a.txt", n)   => ErrNotAContainer
func (f *File) Add(child Node) error {
	return nil
}

// CHANGE CODE ABOVE THIS LINE
