package compactionmerger

import (
	"fmt"
	"slices"
	"testing"
)

func segments(count, each int) [][]string {
	out := make([][]string, count)
	for s := range out {
		seg := make([]string, each)
		for i := range seg {
			seg[i] = fmt.Sprintf("s%03d-r%07d", s, i)
		}
		out[s] = seg
	}
	return out
}

func check(t *testing.T, block []string, written int, in [][]string) {
	t.Helper()
	want := make([]string, 0)
	for _, segment := range in {
		want = append(want, segment...)
	}
	if written != len(want) {
		t.Fatalf("written = %d, want %d", written, len(want))
	}
	if len(block) != len(want) {
		t.Fatalf("block holds %d slots, want %d", len(block), len(want))
	}
	got := slices.Clone(block)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		lost := 0
		for _, slot := range block {
			if slot == "" {
				lost++
			}
		}
		t.Fatalf("the merged block is not the union of the segments: %d slots are empty and records were overwritten", lost)
	}
}

func TestMergeSegments(t *testing.T) {
	cases := []struct {
		name     string
		segments [][]string
		workers  int
	}{
		{"empty", nil, 4},
		{"no_workers", segments(2, 4), 0},
		{"single_segment", segments(1, 500), 4},
		{"two_tiny_segments", segments(2, 1), 4},
		{"many_small_segments", segments(16, 8), 8},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			block, written := MergeSegments(tc.segments, tc.workers)
			if len(tc.segments) == 0 || tc.workers <= 0 {
				if block != nil || written != 0 {
					t.Fatalf("MergeSegments() = %v, %d, want nil, 0", block, written)
				}
				return
			}
			check(t, block, written, tc.segments)
		})
	}
}

// TestMergeSegmentsUnderLoad is the graded constraint: a real compaction merges
// many segments at once and every record must survive. Reading the cursor
// outside the lock hands the same slot to several workers.
func TestMergeSegmentsUnderLoad(t *testing.T) {
	in := segments(16, 5_000)
	block, written := MergeSegments(in, 16)
	check(t, block, written, in)
}
