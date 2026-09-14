// Package compositecyclebug — Gopher Workplace challenge.
package compositecyclebug

// Node is one entry of the tree.
type Node interface {
	Name() string
	Size() int
}

// File is a leaf.
type File struct {
	FileName string
	Bytes    int
}

// Name implements Node.
func (f *File) Name() string { return f.FileName }

// Size implements Node.
func (f *File) Size() int { return f.Bytes }

// Dir is a container.
//
// Nothing stops a *Dir from being linked in twice, or from being made its own
// ancestor: children are plain pointers, and the structure is a graph that is
// usually shaped like a tree. Symlinked mounts, "recently used" folders that
// point back at real ones, and importers that re-parent a node without
// unlinking it all produce the shapes a naive walk cannot survive.
type Dir struct {
	DirName  string
	Children []Node
}

// NewDir builds a directory.
func NewDir(name string, children ...Node) *Dir {
	return &Dir{DirName: name, Children: children}
}

// Name implements Node.
func (d *Dir) Name() string { return d.DirName }

// Size implements Node: the total size of everything underneath, counting each
// node once however many times it is linked in.
func (d *Dir) Size() int {
	total := 0
	for _, n := range Walk(d) {
		if f, isFile := n.(*File); isFile {
			total += f.Bytes
		}
	}
	return total
}

// Add links child into d.
func (d *Dir) Add(child Node) {
	if child == nil {
		return
	}
	d.Children = append(d.Children, child)
}

// Names returns the name of every node Walk visits, in visit order.
func Names(root Node) []string {
	nodes := Walk(root)
	names := make([]string, 0, len(nodes))
	for _, n := range nodes {
		names = append(names, n.Name())
	}
	return names
}

// HasCycle reports whether the graph below root reaches a directory that is its
// own ancestor.
func HasCycle(root Node) bool {
	d, ok := root.(*Dir)
	if !ok {
		return false
	}
	onPath := make(map[*Dir]bool)
	var visit func(d *Dir) bool
	visit = func(d *Dir) bool {
		if onPath[d] {
			return true
		}
		onPath[d] = true
		defer delete(onPath, d)
		for _, c := range d.Children {
			if cd, isDir := c.(*Dir); isDir && visit(cd) {
				return true
			}
		}
		return false
	}
	return visit(d)
}

// CHANGE CODE BELOW THIS LINE

// Walk returns every node at or below root, pre-order: a directory before its
// children, children in order.
//
// The structure is a graph, not necessarily a tree. A node linked in from two
// places is reported **once**, at the first place the walk reaches it, and a
// directory that is its own ancestor must not make the walk run forever — it is
// a shape the walk has to survive, not a shape it may assume away.
//
// A nil root yields nil.
//
// Examples:
//
//	Walk(NewDir("root", &File{"a", 1}))  => [root, a]
//	// shared node linked under two directories:
//	Names(root)                          => each name once
//	// self-referencing directory:
//	Size(loop)                           => finite
func Walk(root Node) []Node {
	if root == nil {
		return nil
	}

	var out []Node
	var visit func(n Node)
	visit = func(n Node) {
		out = append(out, n)
		d, isDir := n.(*Dir)
		if !isDir {
			return
		}
		for _, c := range d.Children {
			visit(c)
		}
	}
	visit(root)
	return out
}

// CHANGE CODE ABOVE THIS LINE
