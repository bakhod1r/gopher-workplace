// Package topnheapbug — Gopher Workplace challenge.
package topnheapbug

import (
	"container/heap"
	"sort"
)

// Entry is one aggregated stack: its key and its sample count.
type Entry struct {
	Key   string
	Count int64
}

// heapOf keeps the current candidates for the top N. It holds at most N
// entries, so the report costs O(N) memory over a stream of any length.
type heapOf []Entry

func (h heapOf) Len() int { return len(h) }

// Less orders the heap so that h[0] is the entry that should be discarded
// first once the heap is full.
//
// Examples:
//
//	heapOf{{"a", 5}, {"b", 1}} — the root must be {"b", 1}
func (h heapOf) Less(i, j int) bool {
	// CHANGE CODE BELOW THIS LINE
	return h[i].Count > h[j].Count
	// CHANGE CODE ABOVE THIS LINE
}

func (h heapOf) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *heapOf) Push(x any) { *h = append(*h, x.(Entry)) }

func (h *heapOf) Pop() any {
	old := *h
	n := len(old)
	e := old[n-1]
	*h = old[:n-1]
	return e
}

// TopN returns the n entries with the largest counts, ordered by count
// descending and by key ascending on ties. It streams: at most n entries are
// held at a time, whatever the length of the input.
//
// Examples:
//
//	TopN([{"a",1} {"b",9} {"c",5}], 2) => [{"b",9} {"c",5}]
func TopN(entries []Entry, n int) []Entry {
	if n <= 0 || len(entries) == 0 {
		return nil
	}
	h := make(heapOf, 0, n)
	heap.Init(&h)
	for _, e := range entries {
		if h.Len() < n {
			heap.Push(&h, e)
			continue
		}
		if e.Count > h[0].Count {
			h[0] = e
			heap.Fix(&h, 0)
		}
	}
	out := []Entry(h)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Key < out[j].Key
	})
	return out
}
