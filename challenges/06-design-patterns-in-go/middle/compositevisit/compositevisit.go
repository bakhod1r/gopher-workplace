// Package compositevisit — Gopher Workplace challenge.
package compositevisit

// Visitor is handed every node of a tree, one call per node, with the concrete
// type already resolved — so a visitor never type-switches.
type Visitor interface {
	VisitFile(f File)
	VisitDir(d *Dir)
}

// Node is one entry in the tree. Accept drives the traversal: the node reports
// itself to the visitor and, if it has children, lets them report themselves.
type Node interface {
	Accept(v Visitor)
}

// File is a leaf node.
type File struct {
	FileName string
	Bytes    int
}

// Accept reports f to the visitor.
func (f File) Accept(v Visitor) {
	// TODO(candidate): report this file to the visitor.
	panic("not implemented")
}

// Dir is a composite node holding other nodes.
type Dir struct {
	DirName  string
	Children []Node
}

// Accept reports d to the visitor and then lets every child report itself, in
// order — so the traversal is pre-order: a directory is visited before anything
// underneath it.
//
// Examples:
//
//	NewDir("root", File{"a", 1}).Accept(v)  // v.VisitDir(root), then v.VisitFile(a)
func (d *Dir) Accept(v Visitor) {
	// TODO(candidate): report this directory, then let the children report.
	panic("not implemented")
}

// NewDir builds a directory with the given name and children.
func NewDir(name string, children ...Node) *Dir {
	return &Dir{DirName: name, Children: children}
}

// FuncVisitor adapts a pair of functions to Visitor. Either function may be nil,
// in which case that kind of node is ignored.
type FuncVisitor struct {
	File func(File)
	Dir  func(*Dir)
}

// VisitFile implements Visitor.
func (fv FuncVisitor) VisitFile(f File) {
	if fv.File != nil {
		fv.File(f)
	}
}

// VisitDir implements Visitor.
func (fv FuncVisitor) VisitDir(d *Dir) {
	if fv.Dir != nil {
		fv.Dir(d)
	}
}

// Names returns the name of every node at or below root, in visit order:
// a directory comes before its children, and children keep their order.
// A nil root yields nil.
//
// Examples:
//
//	Names(nil)                                   => nil
//	Names(File{"a", 1})                          => ["a"]
//	Names(NewDir("d", File{"a", 1}, NewDir("s"))) => ["d", "a", "s"]
func Names(root Node) []string {
	// TODO(candidate): collect the names with a visitor.
	panic("not implemented")
}

// TotalSize returns the sum of the Bytes of every file at or below root.
// Directories contribute nothing. A nil root is 0.
//
// Examples:
//
//	TotalSize(nil)                                   => 0
//	TotalSize(NewDir("d", File{"a", 3}, File{"b", 4})) => 7
func TotalSize(root Node) int {
	// TODO(candidate): sum the file sizes with a visitor.
	panic("not implemented")
}
