// Package compositecount — Gopher Workplace challenge.
package compositecount

// Node is one entry in the tree: either a File (leaf) or a Dir (composite).
type Node interface {
	Name() string
}

// File is a leaf node.
type File struct {
	FileName string
}

// Name reports the file's name.
func (f File) Name() string { return f.FileName }

// Dir is a composite node holding other nodes.
type Dir struct {
	DirName  string
	Children []Node
}

// Name reports the directory's name.
func (d *Dir) Name() string { return d.DirName }

// NewDir builds a directory with the given name and children.
func NewDir(name string, children ...Node) *Dir {
	return &Dir{DirName: name, Children: children}
}

// CountFiles reports how many leaves sit at or below n, at any depth.
// A nil node counts as zero.
//
// Examples:
//
//	CountFiles(File{"a"})                         => 1
//	CountFiles(NewDir("d"))                       => 0
//	CountFiles(NewDir("d", File{"a"}, File{"b"})) => 2
func CountFiles(n Node) int {
	// TODO(candidate): count the File nodes at or below n.
	panic("not implemented")
}

// CountDirs reports how many directories sit at or below n, counting n itself
// when n is a directory. A nil node counts as zero.
//
// Examples:
//
//	CountDirs(File{"a"})                        => 0
//	CountDirs(NewDir("d"))                      => 1
//	CountDirs(NewDir("d", NewDir("sub")))       => 2
func CountDirs(n Node) int {
	// TODO(candidate): count the Dir nodes at or below n, including n.
	panic("not implemented")
}

// Count reports both totals in a single traversal of the tree: the number of
// files below n, and the number of directories at or below n.
//
// Examples:
//
//	Count(nil)                                  => 0, 0
//	Count(File{"a"})                            => 1, 0
//	Count(NewDir("d", File{"a"}, NewDir("s")))  => 1, 2
func Count(n Node) (files, dirs int) {
	// TODO(candidate): walk the tree once, tallying both kinds.
	panic("not implemented")
}
