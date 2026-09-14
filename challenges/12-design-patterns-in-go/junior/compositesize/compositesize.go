// Package compositesize — Gopher Workplace challenge.
package compositesize

// Node is one entry in the tree. A File and a Dir answer the same two
// questions, so callers never have to ask which one they are holding.
type Node interface {
	Name() string
	Size() int
}

// File is a leaf: it holds bytes and no children.
type File struct {
	FileName string
	Bytes    int
}

// Name reports the file's own name.
func (f File) Name() string { return f.FileName }

// Size reports the file's own byte count.
//
// Examples:
//
//	File{"a.txt", 12}.Size() => 12
//	File{"empty", 0}.Size()  => 0
func (f File) Size() int {
	// TODO(candidate): report the file's byte count.
	panic("not implemented")
}

// Dir is a composite: it holds other nodes, which may themselves be dirs.
type Dir struct {
	DirName  string
	Children []Node
}

// Name reports the directory's own name.
func (d *Dir) Name() string { return d.DirName }

// Add appends children to d and returns d, so calls can be chained.
//
// Examples:
//
//	NewDir("root").Add(File{"a", 1}, File{"b", 2}).Size() => 3
func (d *Dir) Add(children ...Node) *Dir {
	// TODO(candidate): append the children and return d.
	panic("not implemented")
}

// Size reports the total byte count of everything under d, at any depth.
// A directory contributes nothing of its own; an empty directory is 0.
//
// Examples:
//
//	NewDir("empty").Size()                              => 0
//	NewDir("d").Add(File{"a", 3}).Size()                => 3
//	NewDir("d").Add(NewDir("s").Add(File{"a", 3})).Size() => 3
func (d *Dir) Size() int {
	// TODO(candidate): sum the sizes of the children.
	panic("not implemented")
}

// NewDir builds an empty directory with the given name.
func NewDir(name string) *Dir { return &Dir{DirName: name} }
