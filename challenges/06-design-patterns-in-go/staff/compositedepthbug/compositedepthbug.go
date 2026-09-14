// Package compositedepthbug — Gopher Workplace challenge.
package compositedepthbug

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

// Visitor receives each node of a walk, in pre-order.
type Visitor func(n Node)

// Names returns the name of every node at or below root, in walk order.
func Names(root Node) []string {
	var names []string
	Walk(root, func(n Node) { names = append(names, n.Name()) })
	return names
}

// TotalSize returns the total size of the files at or below root.
func TotalSize(root Node) int {
	total := 0
	Walk(root, func(n Node) {
		if f, isFile := n.(*File); isFile {
			total += f.Bytes
		}
	})
	return total
}

// CHANGE CODE BELOW THIS LINE

// Walk visits every node at or below root in pre-order — a directory before its
// children, children in order — calling visit for each.
//
// The trees this runs on are user-shaped: a sync client that nests one directory
// per path segment, an importer that mirrors a remote hierarchy, a malicious
// archive. Depth is therefore attacker-controlled and unbounded, while the
// runtime's stack is not: a walk whose stack grows with the depth of the tree
// dies with `fatal error: stack overflow`, which no recover can catch and which
// takes the whole process, not just the request.
//
// So the walk's own stack usage must be **constant** — independent of how deep
// the tree goes. The graded test measures the call depth at the deepest node.
//
// A nil root visits nothing.
//
// Examples:
//
//	Names(NewDir("root", &File{"a", 1}))  => [root a]
//	// a chain 100_000 directories deep:
//	len(Names(chain))                     => 100_001, and the process survives
func Walk(root Node, visit Visitor) {
	if root == nil {
		return
	}

	visit(root)
	d, isDir := root.(*Dir)
	if !isDir {
		return
	}
	for _, c := range d.Children {
		Walk(c, visit)
	}
}

// CHANGE CODE ABOVE THIS LINE
