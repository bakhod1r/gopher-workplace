package ledgerposting

import (
	"errors"
	"sync"
	"testing"
)

func TestPost(t *testing.T) {
	cases := []struct {
		name        string
		entries     []Entry
		wantErrAt   int
		wantBalance int64
		wantLen     int
	}{
		{"single_credit", []Entry{{"cash", 500}}, -1, 500, 1},
		{"debit_and_credit", []Entry{{"cash", 500}, {"fees", -50}}, -1, 450, 2},
		{"zero_rejected", []Entry{{"cash", 0}}, 0, 0, 0},
		{"zero_between_valid", []Entry{{"cash", 100}, {"cash", 0}, {"cash", 25}}, 1, 125, 2},
		{"many_postings", []Entry{{"a", 1}, {"b", 2}, {"c", 3}, {"d", 4}}, -1, 10, 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := NewLedger()
			for i, e := range tc.entries {
				err := l.Post(e)
				if i == tc.wantErrAt {
					if !errors.Is(err, ErrZeroAmount) {
						t.Fatalf("Post(%v) err = %v, want ErrZeroAmount", e, err)
					}
					continue
				}
				if err != nil {
					t.Fatalf("Post(%v) err = %v, want nil", e, err)
				}
			}
			if got := l.Balance(); got != tc.wantBalance {
				t.Errorf("Balance() = %d, want %d", got, tc.wantBalance)
			}
			if got := l.Len(); got != tc.wantLen {
				t.Errorf("Len() = %d, want %d", got, tc.wantLen)
			}
		})
	}
}

// TestConcurrentPostings runs the billing workers together; the ledger must
// survive every posting and end on the exact total.
func TestConcurrentPostings(t *testing.T) {
	const workers = 32
	l := NewLedger()

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func(i int) {
			defer wg.Done()
			<-start
			if err := l.Post(Entry{Account: "cash", Amount: 10}); err != nil {
				t.Errorf("Post err = %v, want nil", err)
			}
		}(i)
	}
	close(start)
	wg.Wait()

	if got := l.Balance(); got != workers*10 {
		t.Errorf("Balance() = %d, want %d", got, workers*10)
	}
	if got := l.Len(); got != workers {
		t.Errorf("Len() = %d, want %d", got, workers)
	}
}
