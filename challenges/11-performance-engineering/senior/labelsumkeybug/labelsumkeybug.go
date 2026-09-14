// Package labelsumkeybug — Gopher Workplace challenge.
package labelsumkeybug

// Sample is one profile sample carrying pprof labels.
type Sample struct {
	Labels map[string]string
	Value  int64
}

// SumByLabel groups a profile by the value of one label key. Samples that
// lack the key — including those with no labels at all — belong to the ""
// group: unlabelled work is real work, and dropping it makes the shares add
// up to less than the profile.
//
// Examples:
//
//	SumByLabel([{{"kind":"read"},3}], "kind") => {"read":3}
func SumByLabel(samples []Sample, key string) map[string]int64 {
	out := make(map[string]int64)
	for _, s := range samples {
		if s.Value <= 0 {
			continue
		}
		// CHANGE CODE BELOW THIS LINE
		v, ok := s.Labels[key]
		if !ok {
			continue
		}
		// CHANGE CODE ABOVE THIS LINE
		out[v] += s.Value
	}
	return out
}

// Total returns the sum of every group.
//
// Examples:
//
//	Total({"read": 3, "": 5}) => 8
func Total(groups map[string]int64) int64 {
	var total int64
	for _, v := range groups {
		total += v
	}
	return total
}
