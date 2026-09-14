package playlistprefetcher

import (
	"fmt"
	"testing"
	"time"
)

func items(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("%0*d", i+1, 0)
	}
	return out
}

func length(item string) int {
	return len(item)
}

func TestPrefetchPlaylists(t *testing.T) {
	cases := []struct {
		name     string
		items    []string
		blocking bool
	}{
		{"empty", nil, false},
		{"single", items(1), false},
		{"pair", items(2), false},
		{"small", items(6), false},
		{"large", items(24), false},
		{"snapshot_taken_after_wait", items(8), true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !tc.blocking {
				got := PrefetchPlaylists(tc.items, length)
				if len(got) != len(tc.items) {
					t.Fatalf("len = %d, want %d", len(got), len(tc.items))
				}
				for i, item := range tc.items {
					if got[i] != len(item) {
						t.Errorf("counts[%d] = %d, want %d", i, got[i], len(item))
					}
				}
				return
			}

			release := make(chan struct{})
			done := make(chan []int, 1)
			go func() {
				done <- PrefetchPlaylists(tc.items, func(item string) int {
					<-release
					return len(item)
				})
			}()

			select {
			case <-done:
				t.Fatal("returned while every worker was still blocked: the snapshot was taken too early")
			case <-time.After(200 * time.Millisecond):
			}

			close(release)
			select {
			case got := <-done:
				for i, item := range tc.items {
					if got[i] != len(item) {
						t.Errorf("counts[%d] = %d, want %d", i, got[i], len(item))
					}
				}
			case <-time.After(5 * time.Second):
				t.Fatal("did not return after the workers were released")
			}
		})
	}
}
