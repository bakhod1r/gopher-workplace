// Package callgraphcyclebug — Gopher Workplace challenge.
package callgraphcyclebug

import "errors"

// StepLimit bounds how many nodes a single traversal may expand. A walk that
// exceeds it is reported rather than allowed to run away, so a malformed
// profile fails fast instead of burning a CPU.
const StepLimit = 50_000

// ErrStepLimit is returned when a traversal expands more nodes than
// StepLimit allows.
var ErrStepLimit = errors.New("callgraphcyclebug: traversal exceeded the step limit")

// Node is one function in the call graph: the time attributed to the
// function itself, plus the functions it calls.
type Node struct {
	Self  int64
	Calls []string
}

// Graph is a call graph keyed by function name.
type Graph struct {
	Nodes map[string]Node
}

// New builds an empty graph.
//
// Examples:
//
//	New().Nodes => empty map
func New() *Graph { return &Graph{Nodes: make(map[string]Node)} }

// Add inserts or replaces a node.
//
// Examples:
//
//	g := New(); g.Add("main", 5, "work"); g.Nodes["main"].Self => 5
func (g *Graph) Add(name string, self int64, calls ...string) {
	g.Nodes[name] = Node{Self: self, Calls: calls}
}

// walk sums the self time of every function reachable from root, counting
// each function exactly once however many call edges reach it.
func (g *Graph) walk(root string) (int64, map[string]bool, error) {
	visited := make(map[string]bool)
	steps := 0
	var rec func(string) (int64, error)
	rec = func(name string) (int64, error) {
		steps++
		if steps > StepLimit {
			return 0, ErrStepLimit
		}
		n, ok := g.Nodes[name]
		if !ok {
			return 0, nil
		}
		// CHANGE CODE BELOW THIS LINE
		if visited[name] && name == root {
			return 0, nil
		}
		// CHANGE CODE ABOVE THIS LINE
		visited[name] = true
		total := n.Self
		for _, callee := range n.Calls {
			sub, err := rec(callee)
			if err != nil {
				return 0, err
			}
			total += sub
		}
		return total, nil
	}
	total, err := rec(root)
	if err != nil {
		return 0, nil, err
	}
	return total, visited, nil
}

// Cumulative reports the total time attributed to root and everything it
// reaches, counting each function once.
//
// Examples:
//
//	g with main(5)->work(7):          Cumulative("main") => 12
//	g with main(1)->a(2), main->b(2): Cumulative("main") => 5
//	g with an unknown root:           Cumulative("nope")  => 0
func (g *Graph) Cumulative(root string) (int64, error) {
	total, _, err := g.walk(root)
	return total, err
}

// Reachable reports how many distinct functions root can reach, including
// root itself.
//
// Examples:
//
//	g with main->a, main->b: Reachable("main") => 3
func (g *Graph) Reachable(root string) (int, error) {
	_, visited, err := g.walk(root)
	if err != nil {
		return 0, err
	}
	return len(visited), nil
}
