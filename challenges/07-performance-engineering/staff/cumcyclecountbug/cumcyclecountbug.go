// Package cumcyclecountbug — Gopher Workplace challenge.
package cumcyclecountbug

// Sample is one collected stack: Stack[0] is the leaf (the frame that was
// running) and the last element is the root. Nanos is the time attributed to
// this sample.
type Sample struct {
	Stack []string
	Nanos int64
}

// Cumulative reports, per function, the total time of every sample whose stack
// contains that function. A function contributes its sample's time once, no
// matter how many times it appears on that one stack: a recursive call chain
// still spent the sample's time only once.
//
// Examples:
//
//	Cumulative([{["a","b"],10}]) => map[a:10 b:10]
//	Cumulative([{["f","f","f"],10}]) => map[f:10]
//	Cumulative([{["a"],10},{["a"],5}]) => map[a:15]
func Cumulative(samples []Sample) map[string]int64 {
	out := make(map[string]int64)
	for _, s := range samples {
		// CHANGE CODE BELOW THIS LINE
		for _, fn := range s.Stack {
			out[fn] += s.Nanos
		}
		// CHANGE CODE ABOVE THIS LINE
	}
	return out
}

// Self reports, per function, the time attributed to samples where that
// function was the leaf frame.
//
// Examples:
//
//	Self([{["a","b"],10}]) => map[a:10]
func Self(samples []Sample) map[string]int64 {
	out := make(map[string]int64)
	for _, s := range samples {
		if len(s.Stack) == 0 {
			continue
		}
		out[s.Stack[0]] += s.Nanos
	}
	return out
}

// TotalNanos is the wall time the whole profile accounts for.
//
// Examples:
//
//	TotalNanos([{["a"],10},{["b"],5}]) => 15
func TotalNanos(samples []Sample) int64 {
	var total int64
	for _, s := range samples {
		total += s.Nanos
	}
	return total
}

// CumulativeOf is the cumulative time of one function.
//
// Examples:
//
//	CumulativeOf([{["f","f"],10}], "f") => 10
func CumulativeOf(samples []Sample, fn string) int64 {
	return Cumulative(samples)[fn]
}
