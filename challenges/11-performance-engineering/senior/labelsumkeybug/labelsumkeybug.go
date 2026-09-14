// Package labelsumkeybug — Gopher Workplace challenge.
package labelsumkeybug

import (
	"cmp"
	"slices"
	"strings"
)

// Sample is one measurement carrying a set of labels.
type Sample struct {
	Labels map[string]string
	Value  int64
}

// Group is one aggregated label combination.
type Group struct {
	Key   string
	Total int64
}

// SumByLabels sums sample values per distinct combination of the given label
// values. The key is those values in the order of keys, separated by "|"; a
// label a sample does not carry contributes an empty value. Groups come back
// heaviest first, ties by key A to Z.
//
// Examples:
//
//	SumByLabels([{{"a":"x"}, 2}], ["a"]) => [{x 2}]
func SumByLabels(samples []Sample, keys []string) []Group {
	totals := make(map[string]int64)
	for _, s := range samples {
		var sb strings.Builder
		for _, k := range keys {
			// CHANGE CODE BELOW THIS LINE
			sb.WriteString(s.Labels[k])
			// CHANGE CODE ABOVE THIS LINE
		}
		totals[sb.String()] += s.Value
	}
	out := make([]Group, 0, len(totals))
	for k, v := range totals {
		out = append(out, Group{k, v})
	}
	slices.SortFunc(out, func(a, b Group) int {
		if c := cmp.Compare(b.Total, a.Total); c != 0 {
			return c
		}
		return cmp.Compare(a.Key, b.Key)
	})
	return out
}
