package tdigestmergebug

import "testing"

func TestAddAndQuantile(t *testing.T) {
	d := NewDigest()
	for i := 1; i <= 100; i++ {
		d.Add(float64(i))
	}
	if got, want := d.Count(), int64(100); got != want {
		t.Errorf("Count = %d, want %d", got, want)
	}
	if got, want := d.Quantile(0.5), 50.0; got != want {
		t.Errorf("Quantile(0.5) = %v, want %v", got, want)
	}
	if got, want := d.Quantile(0.99), 99.0; got != want {
		t.Errorf("Quantile(0.99) = %v, want %v", got, want)
	}
}

func TestEmptyDigest(t *testing.T) {
	d := NewDigest()
	if got := d.Quantile(0.5); got != 0 {
		t.Errorf("Quantile on empty = %v, want 0", got)
	}
	if got := d.Count(); got != 0 {
		t.Errorf("Count on empty = %d, want 0", got)
	}
}

// TestMergeOfUnitWeights passes even with the bug: every centroid in the other
// digest already has weight one, so there is nothing to lose.
func TestMergeOfUnitWeights(t *testing.T) {
	a, b := NewDigest(), NewDigest()
	a.Add(1)
	a.Add(2)
	b.Add(3)
	b.Add(4)
	a.Merge(b)
	if got, want := a.Count(), int64(4); got != want {
		t.Errorf("Count after merge = %d, want %d", got, want)
	}
	if got, want := a.Quantile(1), 4.0; got != want {
		t.Errorf("Quantile(1) = %v, want %v", got, want)
	}
}

func TestMergePreservesCount(t *testing.T) {
	a, b := NewDigest(), NewDigest()
	a.AddWeighted(10, 3)
	b.AddWeighted(20, 7)
	a.Merge(b)
	if got, want := a.Count(), int64(10); got != want {
		t.Errorf("Count after merge = %d, want %d — the merged digest lost the sample counts of the other digest", got, want)
	}
	if got, want := a.Quantile(0.9), 20.0; got != want {
		t.Errorf("Quantile(0.9) = %v, want %v — the heavy centroid was merged as a single sample", got, want)
	}
}

func TestMergeIntoSharedValue(t *testing.T) {
	a, b := NewDigest(), NewDigest()
	a.AddWeighted(5, 2)
	b.AddWeighted(5, 8)
	a.Merge(b)
	if got, want := a.Count(), int64(10); got != want {
		t.Errorf("Count after merge = %d, want %d — merging onto an existing centroid dropped its weight", got, want)
	}
	if got := a.Centroids(); len(got) != 1 || got[0].Weight != 10 {
		t.Errorf("Centroids = %v, want one centroid of weight 10", got)
	}
}

// TestMergeMatchesConcatenatedStream is the staff dial: merging two shard
// digests must produce exactly the digest of the concatenated stream, at a
// hundred thousand samples.
func TestMergeMatchesConcatenatedStream(t *testing.T) {
	const n = 100000

	shardA, shardB, whole := NewDigest(), NewDigest(), NewDigest()
	seed := uint64(7)
	for i := 0; i < n; i++ {
		seed = seed*6364136223846793005 + 1442695040888963407
		v := float64(seed>>40) / 16
		whole.Add(v)
		if i%2 == 0 {
			shardA.Add(v)
		} else {
			shardB.Add(v)
		}
	}
	shardA.Merge(shardB)

	if got, want := shardA.Count(), whole.Count(); got != want {
		t.Fatalf("merged Count = %d, want %d — the merge dropped the other digest's sample counts", got, want)
	}
	for _, q := range []float64{0.5, 0.9, 0.99, 1} {
		if got, want := shardA.Quantile(q), whole.Quantile(q); got != want {
			t.Errorf("merged Quantile(%v) = %v, want %v — the merged quantiles do not match the concatenated stream", q, got, want)
		}
	}
	if got, want := len(shardA.Centroids()), len(whole.Centroids()); got != want {
		t.Errorf("merged centroid count = %d, want %d", got, want)
	}
}

func TestMergeIsAssociativeOverThreeShards(t *testing.T) {
	shards := make([]*Digest, 3)
	whole := NewDigest()
	for s := range shards {
		shards[s] = NewDigest()
		for i := 1; i <= 50; i++ {
			v := float64((i * (s + 1)) % 37)
			shards[s].AddWeighted(v, int64(s+1))
			whole.AddWeighted(v, int64(s+1))
		}
	}
	merged := NewDigest()
	for _, s := range shards {
		merged.Merge(s)
	}
	if got, want := merged.Count(), whole.Count(); got != want {
		t.Fatalf("Count over three shards = %d, want %d", got, want)
	}
	for _, q := range []float64{0.25, 0.5, 0.75} {
		if got, want := merged.Quantile(q), whole.Quantile(q); got != want {
			t.Errorf("Quantile(%v) = %v, want %v — weighted centroids were folded in as single samples", q, got, want)
		}
	}
}
