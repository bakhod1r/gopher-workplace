// Package compositefind — Gopher Workplace challenge.
package compositefind

// Node is one entry in the tree. Files and directories answer the same
// question — what are you called — which is what lets a lookup walk past both
// without knowing which it is holding.
type Node interface {
	Name() string
}

// File is a leaf.
type File struct {
	FileName string
	Bytes    int
}

// Name implements Node.
func (f File) Name() string { return f.FileName }

// Dir is a composite node holding other nodes.
type Dir struct {
	DirName  string
	Children []Node
}

// Name implements Node.
func (d *Dir) Name() string { return d.DirName }

// NewDir builds a directory with the given name and children.
func NewDir(name string, children ...Node) *Dir {
	return &Dir{DirName: name, Children: children}
}

// Child returns the direct child of d with the given name. Duplicate names are
// not the tree's problem: the first match wins, in child order.
//
// Examples:
//
//	NewDir("d", File{"a", 1}).Child("a")  => File{"a", 1}, true
//	NewDir("d").Child("a")                => nil, false
func (d *Dir) Child(name string) (Node, bool) {
	// TODO(candidate): find the direct child with that name.
	panic("not implemented")
}

// Find resolves a slash-separated path against root and returns the node it
// names.
//
// The path starts at root's own name: in a tree rooted at "root", the path
// "root/sub/a.txt" names a.txt. Empty segments are ignored, so leading,
// trailing and doubled slashes make no difference. An empty path — or a path
// that is only slashes — names root itself.
//
// Descending into a file fails: a leaf has no children, so "root/a.txt/x" is not
// found rather than an error.
//
// Examples:
//
//	Find(root, "")                => root, true
//	Find(root, "root")            => root, true
//	Find(root, "root/sub/a.txt")  => the file, true
//	Find(root, "/root//sub/")     => the sub dir, true
//	Find(root, "other")           => nil, false
//	Find(nil, "root")             => nil, false
func Find(root Node, path string) (Node, bool) {
	// TODO(candidate): walk the path one segment at a time from root.
	panic("not implemented")
}

// Paths returns the full path of every node at or below root, root first and
// children in order — the same order a pre-order walk visits them in. Every path
// it returns resolves with Find. A nil root yields nil.
//
// Examples:
//
//	Paths(NewDir("root", File{"a", 1}, NewDir("sub", File{"b", 2})))
//	  => ["root", "root/a", "root/sub", "root/sub/b"]
func Paths(root Node) []string {
	// TODO(candidate): build each node's path as the walk descends.
	panic("not implemented")
}

// Exists reports whether path resolves.
//
// Examples:
//
//	Exists(root, "root/sub")  => true
func Exists(root Node, path string) bool {
	// TODO(candidate): answer with Find.
	panic("not implemented")
}
