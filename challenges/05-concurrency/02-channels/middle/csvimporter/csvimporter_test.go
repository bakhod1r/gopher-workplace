package csvimporter

import (
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

func feed(rows ...string) <-chan string {
	ch := make(chan string, len(rows))
	for _, r := range rows {
		ch <- r
	}
	close(ch)
	return ch
}

// upperUnlessBad accepts any row but "bad".
func upperUnlessBad(row string) (string, bool) {
	if row == "bad" {
		return "", false
	}
	return strings.ToUpper(row), true
}

func TestImportRows(t *testing.T) {
	cases := []struct {
		name         string
		rows         []string
		workers      int
		wantImported []string
		wantRejected int
	}{
		{"all_parse", []string{"a", "b", "c"}, 2, []string{"A", "B", "C"}, 0},
		{"one_rejected", []string{"a", "bad"}, 2, []string{"A"}, 1},
		{"all_rejected", []string{"bad", "bad"}, 3, nil, 2},
		{"single_worker", []string{"c", "a", "b"}, 1, []string{"A", "B", "C"}, 0},
		{"zero_workers_means_one", []string{"a", "bad"}, 0, []string{"A"}, 1},
		{"no_rows", nil, 4, nil, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			imported, rejected := ImportRows(feed(tc.rows...), tc.workers, upperUnlessBad)
			if !reflect.DeepEqual(imported, tc.wantImported) {
				t.Errorf("imported = %v, want %v", imported, tc.wantImported)
			}
			if rejected != tc.wantRejected {
				t.Errorf("rejected = %d, want %d", rejected, tc.wantRejected)
			}
		})
	}
}

func TestResultIsSortedRegardlessOfWorkerOrder(t *testing.T) {
	var rows []string
	for i := 999; i >= 0; i-- {
		rows = append(rows, "r"+strconv.Itoa(i))
	}
	imported, rejected := ImportRows(feed(rows...), 8, func(row string) (string, bool) { return row, true })
	if rejected != 0 {
		t.Errorf("rejected = %d, want 0", rejected)
	}
	if !sort.StringsAreSorted(imported) {
		t.Error("imported is not sorted")
	}
	if len(imported) != 1000 {
		t.Fatalf("len = %d, want 1000", len(imported))
	}
}

func TestEveryRowIsParsedExactlyOnce(t *testing.T) {
	var calls int64
	rows := make([]string, 300)
	for i := range rows {
		rows[i] = "r" + strconv.Itoa(i)
	}
	imported, rejected := ImportRows(feed(rows...), 6, func(row string) (string, bool) {
		atomic.AddInt64(&calls, 1)
		return row, true
	})
	if calls != 300 {
		t.Errorf("parse called %d times, want 300", calls)
	}
	if len(imported)+rejected != 300 {
		t.Errorf("imported %d + rejected %d, want 300", len(imported), rejected)
	}
}

func TestWorkersShareTheRowStream(t *testing.T) {
	const workers = 4
	arrived := make(chan struct{}, workers)
	release := make(chan struct{})

	rows := make(chan string, workers)
	for i := 0; i < workers; i++ {
		rows <- "r" + strconv.Itoa(i)
	}
	close(rows)

	done := make(chan int, 1)
	go func() {
		imported, _ := ImportRows(rows, workers, func(row string) (string, bool) {
			arrived <- struct{}{}
			<-release
			return row, true
		})
		done <- len(imported)
	}()

	for i := 0; i < workers; i++ {
		<-arrived // all workers must be reading the same stream at once
	}
	close(release)

	if got := <-done; got != workers {
		t.Errorf("imported %d rows, want %d", got, workers)
	}
}
