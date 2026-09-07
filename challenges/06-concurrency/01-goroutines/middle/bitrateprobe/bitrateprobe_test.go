package bitrateprobe

import (
	"sync/atomic"
	"testing"
)

// meter reports the bitrate registered for a variant, 0 for unknown ones.
func meter(rates map[string]int, calls *int64) func(string) int {
	return func(v string) int {
		atomic.AddInt64(calls, 1)
		return rates[v]
	}
}

func TestBestVariant(t *testing.T) {
	cases := []struct {
		name     string
		variants []string
		rates    map[string]int
		want     string
	}{
		{"clear_winner", []string{"720p", "1080p", "480p"},
			map[string]int{"720p": 2500, "1080p": 6000, "480p": 900}, "1080p"},
		{"tie_breaks_lexicographically", []string{"720p", "1080p"},
			map[string]int{"720p": 4000, "1080p": 4000}, "1080p"},
		{"all_equal", []string{"c", "a", "b"},
			map[string]int{"c": 1, "a": 1, "b": 1}, "a"},
		{"single_variant", []string{"audio-only"},
			map[string]int{"audio-only": 64}, "audio-only"},
		{"negative_measurements", []string{"broken", "worse"},
			map[string]int{"broken": -1, "worse": -9}, "broken"},
		{"winner_is_last", []string{"a", "b", "z"},
			map[string]int{"a": 1, "b": 2, "z": 3}, "z"},
		{"no_variants", nil, nil, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			got := BestVariant(tc.variants, meter(tc.rates, &calls))
			if got != tc.want {
				t.Fatalf("BestVariant(%v) = %q, want %q", tc.variants, got, tc.want)
			}
			if calls != int64(len(tc.variants)) {
				t.Errorf("measure called %d times, want %d", calls, len(tc.variants))
			}
		})
	}
}
