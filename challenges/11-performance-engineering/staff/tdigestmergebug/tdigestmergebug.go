// Package tdigestmergebug — Gopher Workplace challenge.
package tdigestmergebug

import "sort"

// Centroid is a cluster of samples: their weighted mean and how many samples
// it stands for.
type Centroid struct {
	Mean   float64
	Weight float64
}

// Digest is a bounded sketch of a latency distribution. It never holds more
// than Max centroids, so merging a shard's digest into the global one must
// compress rather than grow.
type Digest struct {
	centroids []Centroid
	max       int
}

// New returns an empty Digest holding at most max centroids. max must be at
// least 2.
func New(max int) *Digest { return &Digest{max: max} }

// Add records one sample.
func (d *Digest) Add(x float64) {
	d.centroids = append(d.centroids, Centroid{Mean: x, Weight: 1})
	d.compress()
}

// Len reports how many centroids the digest holds.
func (d *Digest) Len() int { return len(d.centroids) }

// TotalWeight reports how many samples the digest stands for. Merging must
// never lose weight: a digest of 1000 samples merged into a digest of 500 must
// report 1500.
func (d *Digest) TotalWeight() float64 {
	var w float64
	for _, c := range d.centroids {
		w += c.Weight
	}
	return w
}

// Quantile reports the value at q in [0, 1] by walking the centroids in order.
func (d *Digest) Quantile(q float64) float64 {
	if len(d.centroids) == 0 {
		return 0
	}
	target := q * d.TotalWeight()
	var seen float64
	for _, c := range d.centroids {
		seen += c.Weight
		if seen >= target {
			return c.Mean
		}
	}
	return d.centroids[len(d.centroids)-1].Mean
}

// Merge folds other into d, keeping d within its centroid bound.
func (d *Digest) Merge(other *Digest) {
	d.centroids = append(d.centroids, other.centroids...)
	d.compress()
}

// combine folds two adjacent centroids into one cluster standing for all of
// their samples.
//
// Examples:
//
//	combine({10, 1}, {20, 3}) => {17.5, 4}
func combine(a, b Centroid) Centroid {
	w := a.Weight + b.Weight
	// CHANGE CODE BELOW THIS LINE
	return Centroid{Mean: (a.Mean*a.Weight + b.Mean*b.Weight) / w, Weight: a.Weight}
	// CHANGE CODE ABOVE THIS LINE
}

// compress sorts the centroids and folds adjacent pairs until the digest is
// back inside its bound.
func (d *Digest) compress() {
	sort.Slice(d.centroids, func(i, j int) bool { return d.centroids[i].Mean < d.centroids[j].Mean })
	for len(d.centroids) > d.max {
		out := d.centroids[:0:0]
		for i := 0; i < len(d.centroids); {
			if i+1 < len(d.centroids) {
				out = append(out, combine(d.centroids[i], d.centroids[i+1]))
				i += 2
				continue
			}
			out = append(out, d.centroids[i])
			i++
		}
		d.centroids = out
	}
}
