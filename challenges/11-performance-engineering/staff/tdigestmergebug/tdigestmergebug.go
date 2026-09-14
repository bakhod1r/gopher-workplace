// Package tdigestmergebug — Gopher Workplace challenge.
package tdigestmergebug

import "sort"

// Centroid is one cluster of the digest: a value and the number of samples
// that landed on it.
type Centroid struct {
	Mean   float64
	Weight int64
}

// Digest is a weighted quantile sketch. Each shard of the service keeps its
// own digest and the aggregator merges them, so a merge must carry the sample
// counts across, not just the values.
type Digest struct {
	centroids []Centroid // sorted by Mean
	total     int64
}

// NewDigest returns an empty digest.
//
// Examples:
//
//	NewDigest().Count() => 0
func NewDigest() *Digest { return &Digest{} }

// Count reports how many samples the digest represents.
func (d *Digest) Count() int64 { return d.total }

// Centroids returns a copy of the digest's centroids, sorted by mean.
func (d *Digest) Centroids() []Centroid {
	return append([]Centroid(nil), d.centroids...)
}

// Add records one sample.
//
// Examples:
//
//	d := NewDigest(); d.Add(5); d.Count() => 1
func (d *Digest) Add(x float64) { d.AddWeighted(x, 1) }

// AddWeighted records w samples of value x at once. Weights below one are
// ignored.
//
// Examples:
//
//	d := NewDigest(); d.AddWeighted(5, 3); d.Count() => 3
func (d *Digest) AddWeighted(x float64, w int64) {
	if w < 1 {
		return
	}
	i := sort.Search(len(d.centroids), func(i int) bool { return d.centroids[i].Mean >= x })
	if i < len(d.centroids) && d.centroids[i].Mean == x {
		d.centroids[i].Weight += w
	} else {
		d.centroids = append(d.centroids, Centroid{})
		copy(d.centroids[i+1:], d.centroids[i:])
		d.centroids[i] = Centroid{Mean: x, Weight: w}
	}
	d.total += w
}

// Merge folds another digest into this one. The result must represent exactly
// the samples both digests represented.
//
// Examples:
//
//	a holds 5 three times, b holds 5 twice: a.Merge(b); a.Count() => 5
func (d *Digest) Merge(o *Digest) {
	for _, c := range o.centroids {
		// CHANGE CODE BELOW THIS LINE
		d.AddWeighted(c.Mean, 1)
		// CHANGE CODE ABOVE THIS LINE
	}
}

// Quantile returns the value at q, with q in [0, 1]. It is the smallest
// centroid mean whose cumulative weight reaches q of the total. An empty
// digest returns 0.
//
// Examples:
//
//	1..100 added once each: Quantile(0.5) => 50
//	1..100 added once each: Quantile(0.99) => 99
func (d *Digest) Quantile(q float64) float64 {
	if d.total == 0 {
		return 0
	}
	if q < 0 {
		q = 0
	}
	if q > 1 {
		q = 1
	}
	want := int64(q * float64(d.total))
	if want < 1 {
		want = 1
	}
	var cum int64
	for _, c := range d.centroids {
		cum += c.Weight
		if cum >= want {
			return c.Mean
		}
	}
	return d.centroids[len(d.centroids)-1].Mean
}
