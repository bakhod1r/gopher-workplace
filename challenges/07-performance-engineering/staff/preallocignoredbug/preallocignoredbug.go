// Package preallocignoredbug — Gopher Workplace challenge.
package preallocignoredbug

// Sample is one raw reading taken from a metrics agent.
type Sample struct {
	Name  string
	Value float64
}

// Scale multiplies every sample value by factor and returns the results in
// order. The output is preallocated because the size is known up front: the
// whole point is that the loop appends into space that already exists.
//
// Examples:
//
//	Scale([]Sample{{"a", 1}, {"b", 2}}, 10) => [10 20]
//	Scale(nil, 2)                           => []
//	Scale([]Sample{{"a", 1.5}}, 2)          => [3]
func Scale(samples []Sample, factor float64) []float64 {
	// CHANGE CODE BELOW THIS LINE
	out := make([]float64, len(samples))
	// CHANGE CODE ABOVE THIS LINE
	for _, s := range samples {
		out = append(out, s.Value*factor)
	}
	return out
}

// Sum adds the scaled values. It exists so the scaling path is exercised
// through a second door: a stray zero at the front of the result is invisible
// to a sum but fatal to anything positional.
//
// Examples:
//
//	Sum([]Sample{{"a", 1}, {"b", 2}}, 2) => 6
func Sum(samples []Sample, factor float64) float64 {
	total := 0.0
	for _, v := range Scale(samples, factor) {
		total += v
	}
	return total
}

// Label pairs each sample name with its scaled value by position.
//
// Examples:
//
//	Label([]Sample{{"a", 1}}, 3) => map[a:3]
func Label(samples []Sample, factor float64) map[string]float64 {
	vals := Scale(samples, factor)
	out := make(map[string]float64, len(samples))
	for i, s := range samples {
		out[s.Name] = vals[i]
	}
	return out
}
