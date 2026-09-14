package mergedropstail

import (
	"reflect"
	"sort"
	"strconv"
	"testing"
	"time"
)

func render(e string) string { return "e:" + e }

// merge runs MergeFeeds with a bound so a wedged merge fails the test instead
// of hanging until the timeout kills the binary.
func merge(t *testing.T, primary, backup []string) []string {
	t.Helper()

	var got []string
	done := make(chan struct{})
	go func() {
		defer close(done)
		got = MergeFeeds(primary, backup, render)
	}()

	select {
	case <-done:
		return got
	case <-time.After(5 * time.Second):
		t.Fatal("MergeFeeds did not return within 5s")
		return nil
	}
}

func TestMergeFeeds(t *testing.T) {
	cases := []struct {
		name    string
		primary []string
		backup  []string
		want    []string
	}{
		{"one_each", []string{"p1"}, []string{"b1"}, []string{"e:b1", "e:p1"}},
		{"primary_only", []string{"p1", "p2"}, nil, []string{"e:p1", "e:p2"}},
		{"backup_only", nil, []string{"b1", "b2"}, []string{"e:b1", "e:b2"}},
		{"both_empty", nil, nil, []string{}},
		{"balanced", []string{"p1", "p2"}, []string{"b1", "b2"},
			[]string{"e:b1", "e:b2", "e:p1", "e:p2"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := merge(t, tc.primary, tc.backup)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("MergeFeeds() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestMergeFeedsDrainsTheLongFeed is the production shape: a short primary and
// a long backup. A merge that stops at the first closed feed loses almost
// everything.
func TestMergeFeedsDrainsTheLongFeed(t *testing.T) {
	const nBackup = 500

	primary := []string{"p1", "p2"}
	backup := make([]string, nBackup)
	want := []string{render("p1"), render("p2")}
	for i := range backup {
		backup[i] = "b" + strconv.Itoa(i)
		want = append(want, render(backup[i]))
	}
	sort.Strings(want)

	got := merge(t, primary, backup)
	if len(got) != len(want) {
		t.Fatalf("merged %d events, want %d — the merge stopped when the primary feed closed", len(got), len(want))
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("merged events do not match the two feeds")
	}
}
