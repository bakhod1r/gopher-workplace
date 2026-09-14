// Package mergesamplescalebug — Gopher Workplace challenge.
package mergesamplescalebug

import "sort"

// Profile is a collected CPU profile reduced to sample counts per stack. The
// stack is already symbolised into a single joined string.
type Profile struct {
	Samples map[string]int64
}

// NewProfile builds an empty profile.
//
// Examples:
//
//	NewProfile().Total() => 0
func NewProfile() *Profile {
	return &Profile{Samples: make(map[string]int64)}
}

// Add records n samples against a stack.
//
// Examples:
//
//	p := NewProfile(); p.Add("main;work", 5); p.Total() => 5
//	p := NewProfile(); p.Add("main;work", 5); p.Add("main;work", 2); p.Total() => 7
func (p *Profile) Add(stack string, n int64) {
	p.Samples[stack] += n
}

// Total reports the sum of every sample count in the profile.
func (p *Profile) Total() int64 {
	var sum int64
	for _, v := range p.Samples {
		sum += v
	}
	return sum
}

// Merge combines two profiles into a new one. A stack that appears in both
// carries the samples of both: merging is addition, never replacement.
//
// Examples:
//
//	a has {x:3}, b has {x:4}      => merged {x:7}
//	a has {x:3}, b has {y:4}      => merged {x:3, y:4}
//	a has {x:3, y:1}, b has {x:4} => merged Total 8
func Merge(a, b *Profile) *Profile {
	out := NewProfile()
	for stack, n := range a.Samples {
		out.Samples[stack] += n
	}
	for stack, n := range b.Samples {
		// CHANGE CODE BELOW THIS LINE
		out.Samples[stack] = n
		// CHANGE CODE ABOVE THIS LINE
	}
	return out
}

// MergeAll folds every profile in ps into one.
//
// Examples:
//
//	MergeAll(nil).Total() => 0
func MergeAll(ps []*Profile) *Profile {
	out := NewProfile()
	for _, p := range ps {
		out = Merge(out, p)
	}
	return out
}

// Entry is one stack and its sample count.
type Entry struct {
	Stack   string
	Samples int64
}

// Hottest reports the n stacks with the most samples, hottest first, ties
// broken by stack name.
func (p *Profile) Hottest(n int) []Entry {
	out := make([]Entry, 0, len(p.Samples))
	for s, v := range p.Samples {
		out = append(out, Entry{Stack: s, Samples: v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Samples != out[j].Samples {
			return out[i].Samples > out[j].Samples
		}
		return out[i].Stack < out[j].Stack
	})
	return out[:min(n, len(out))]
}
