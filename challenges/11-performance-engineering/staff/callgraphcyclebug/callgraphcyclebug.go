// Package callgraphcyclebug — Gopher Workplace challenge.
package callgraphcyclebug

// Graph is a call graph carrying the flat cost of each function and the
// functions it calls. Real call graphs are not trees: a helper is reached from
// several callers, and recursion puts a function on its own path.
type Graph struct {
	Flat  map[string]int64
	Calls map[string][]string
}

// Cum reports the cumulative cost of root: the flat cost of every function
// reachable from it, each counted exactly once however many paths lead to it.
// The walk must terminate on a graph containing cycles.
//
// Cum returns 0 for a root the graph does not know.
//
// Examples:
//
//	a(1) -> b(2), a -> c(4), b -> c: Cum("a") => 7
func (g Graph) Cum(root string) int64 {
	if _, ok := g.Flat[root]; !ok {
		if _, ok := g.Calls[root]; !ok {
			return 0
		}
	}
	seen := make(map[string]bool, len(g.Flat))
	var total int64
	var walk func(string)
	walk = func(n string) {
		// CHANGE CODE BELOW THIS LINE
		total += g.Flat[n]
		if seen[n] {
			return
		}
		// CHANGE CODE ABOVE THIS LINE
		seen[n] = true
		for _, callee := range g.Calls[n] {
			walk(callee)
		}
	}
	walk(root)
	return total
}
