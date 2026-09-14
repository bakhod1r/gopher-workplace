// Package cumcyclecountbug — Gopher Workplace challenge.
package cumcyclecountbug

// Node is one frame in a merged call tree. Flat is the cycles sampled in the
// frame itself; Children are the frames it called.
type Node struct {
	Name     string
	Flat     int64
	Children []*Node
}

// Cum reports the cumulative cycles of n: the cycles sampled in n itself plus
// the cumulative cycles of every subtree below it. Each node in the tree
// contributes its Flat exactly once, so the root's cumulative total equals the
// sum of every Flat in the tree. A nil node contributes nothing.
//
// Examples:
//
//	Cum(&Node{Flat: 3}) => 3
//	Cum(&Node{Flat: 1, Children: []*Node{{Flat: 2}}}) => 3
func Cum(n *Node) int64 {
	if n == nil {
		return 0
	}
	total := n.Flat
	for _, c := range n.Children {
		// CHANGE CODE BELOW THIS LINE
		total += c.Flat + Cum(c)
		// CHANGE CODE ABOVE THIS LINE
	}
	return total
}

// Self reports the share of n's cumulative cycles that were sampled in n
// itself, as a percentage rounded down. A node with no cumulative cycles
// reports 0.
func Self(n *Node) int64 {
	cum := Cum(n)
	if cum == 0 {
		return 0
	}
	return n.Flat * 100 / cum
}
