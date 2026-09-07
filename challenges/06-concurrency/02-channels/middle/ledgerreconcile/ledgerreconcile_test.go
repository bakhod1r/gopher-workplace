package ledgerreconcile

import (
	"reflect"
	"strconv"
	"testing"
)

func feed(ids ...string) <-chan string {
	ch := make(chan string, len(ids))
	for _, id := range ids {
		ch <- id
	}
	close(ch)
	return ch
}

func TestReconcileFeeds(t *testing.T) {
	cases := []struct {
		name       string
		bank, book []string
		want       []string
	}{
		{"one_match", []string{"t1", "t2"}, []string{"t2", "t3"}, []string{"t2"}},
		{"everything_matches", []string{"t1", "t2"}, []string{"t2", "t1"}, []string{"t1", "t2"}},
		{"nothing_matches", []string{"t1"}, []string{"t2"}, nil},
		{"empty_book", []string{"t1"}, nil, nil},
		{"both_empty", nil, nil, nil},
		{"duplicates_collapse", []string{"t1", "t1"}, []string{"t1", "t1"}, []string{"t1"}},
		{"same_id_twice_on_one_side_only", []string{"t9", "t9"}, []string{"t1"}, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ReconcileFeeds(feed(tc.bank...), feed(tc.book...))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("matched = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestResultIsSorted(t *testing.T) {
	var ids []string
	for i := 99; i >= 0; i-- {
		ids = append(ids, "t"+strconv.Itoa(i))
	}
	got := ReconcileFeeds(feed(ids...), feed(ids...))
	if len(got) != 100 {
		t.Fatalf("len = %d, want 100", len(got))
	}
	for i := 1; i < len(got); i++ {
		if got[i-1] >= got[i] {
			t.Fatalf("not sorted at %d: %q then %q", i, got[i-1], got[i])
		}
	}
}

func TestFeedsAreConsumedConcurrently(t *testing.T) {
	bank := make(chan string)
	book := make(chan string)
	done := make(chan []string, 1)

	go func() { done <- ReconcileFeeds(bank, book) }()

	// Neither feed may be drained fully before the other is read from: these
	// interleaved unbuffered sends only complete if both are live.
	bank <- "t1"
	book <- "t1"
	bank <- "t2"
	book <- "t3"
	close(bank)
	close(book)

	if got := <-done; !reflect.DeepEqual(got, []string{"t1"}) {
		t.Errorf("matched = %v, want [t1]", got)
	}
}

func TestOneSideCanFinishFirst(t *testing.T) {
	bank := make(chan string)
	book := make(chan string)
	done := make(chan []string, 1)

	go func() { done <- ReconcileFeeds(bank, book) }()

	bank <- "t1"
	close(bank)
	book <- "t1"
	book <- "t2"
	close(book)

	if got := <-done; !reflect.DeepEqual(got, []string{"t1"}) {
		t.Errorf("matched = %v, want [t1]", got)
	}
}
