// Package quadraticappendbug — Gopher Workplace challenge.
package quadraticappendbug

// Flattener concatenates batches of sample ids into one flat run.
//
// Copied counts the elements moved while building the result. Growing a slice
// by appending moves each element a small constant number of times overall;
// rebuilding the result on every batch moves every element already collected
// once more per batch.
type Flattener struct {
	Copied int
}

// Flatten concatenates the batches in order.
//
// Examples:
//
//	Flatten([][]int{{1, 2}, {3}}) => [1 2 3]
//	Flatten(nil)                  => []
//	Flatten([][]int{{}, {7}})     => [7]
func (f *Flattener) Flatten(batches [][]int) []int {
	out := make([]int, 0)
	for _, b := range batches {
		// CHANGE CODE BELOW THIS LINE
		next := make([]int, len(out)+len(b))
		f.Copied += copy(next, out)
		f.Copied += copy(next[len(out):], b)
		out = next
		// CHANGE CODE ABOVE THIS LINE
	}
	return out
}

// Total sums every id in every batch by flattening first — a second door onto
// the same building loop.
//
// Examples:
//
//	Total([][]int{{1, 2}, {3}}) => 6
func (f *Flattener) Total(batches [][]int) int {
	sum := 0
	for _, v := range f.Flatten(batches) {
		sum += v
	}
	return sum
}

// Count reports how many ids are in the batches.
//
// Examples:
//
//	Count([][]int{{1, 2}, {3}}) => 3
func Count(batches [][]int) int {
	n := 0
	for _, b := range batches {
		n += len(b)
	}
	return n
}
