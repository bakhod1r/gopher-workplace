package snapshotreader

import (
	"sort"
	"strconv"
	"testing"
	"time"
)

func reader(rows ...string) <-chan string {
	ch := make(chan string, len(rows))
	for _, r := range rows {
		ch <- r
	}
	close(ch)
	return ch
}

// read calls ReadSnapshot with a bounded wait and returns the rows sorted,
// since the two readers may interleave in any order.
func read(t *testing.T, live, archive <-chan string) []string {
	t.Helper()

	done := make(chan []string, 1)
	go func() { done <- ReadSnapshot(live, archive) }()

	select {
	case got := <-done:
		sort.Strings(got)
		return got
	case <-time.After(3 * time.Second):
		t.Fatal("ReadSnapshot never returned")
		return nil
	}
}

func equal(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestReadSnapshot(t *testing.T) {
	cases := []struct {
		name          string
		live, archive []string
		want          []string
	}{
		{"both_readers", []string{"l1", "l2"}, []string{"a1"}, []string{"a1", "l1", "l2"}},
		{"live_only", []string{"l1", "l2", "l3"}, nil, []string{"l1", "l2", "l3"}},
		{"archive_only", nil, []string{"a1", "a2"}, []string{"a1", "a2"}},
		{"both_empty", nil, nil, nil},
		{"single_row_each", []string{"l1"}, []string{"a1"}, []string{"a1", "l1"}},
		{"live_heavy", []string{"l1", "l2", "l3", "l4"}, []string{"a1"}, []string{"a1", "l1", "l2", "l3", "l4"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := read(t, reader(tc.live...), reader(tc.archive...))
			want := append([]string(nil), tc.want...)
			sort.Strings(want)
			if !equal(got, want) {
				t.Errorf("ReadSnapshot = %v, want %v", got, want)
			}
		})
	}
}

func TestEveryLiveRowIsRead(t *testing.T) {
	var live []string
	for i := 0; i < 100; i++ {
		live = append(live, "l"+strconv.Itoa(i))
	}
	got := read(t, reader(live...), reader("a1"))
	if len(got) != 101 {
		t.Errorf("read %d rows, want 101 — the live reader was cut short", len(got))
	}
}

func TestStreamingReaders(t *testing.T) {
	live := make(chan string)
	archive := make(chan string)
	done := make(chan []string, 1)

	go func() { done <- ReadSnapshot(live, archive) }()

	for i := 0; i < 3; i++ {
		select {
		case live <- "l" + strconv.Itoa(i):
		case <-time.After(3 * time.Second):
			t.Fatal("the reader stopped taking live rows")
		}
	}
	close(live)
	archive <- "a1"
	close(archive)

	select {
	case got := <-done:
		if len(got) != 4 {
			t.Errorf("read %v, want 4 rows", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ReadSnapshot never returned")
	}
}
