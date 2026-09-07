package ledgerlockorder

import (
	"reflect"
	"strconv"
	"sync"
	"testing"
	"time"
)

func noAudit(Transfer) {}

// apply runs ApplyTransfers with a bound, so a lock-order deadlock fails the
// test instead of hanging until the timeout kills the binary.
func apply(t *testing.T, accounts []string, transfers []Transfer, audit func(Transfer)) map[string]int {
	t.Helper()

	var got map[string]int
	done := make(chan struct{})
	go func() {
		defer close(done)
		got = ApplyTransfers(accounts, transfers, audit)
	}()

	select {
	case <-done:
		return got
	case <-time.After(5 * time.Second):
		t.Fatal("ApplyTransfers did not return within 5s: two transfers are each holding the lock the other needs")
		return nil
	}
}

func TestApplyTransfers(t *testing.T) {
	cases := []struct {
		name      string
		accounts  []string
		transfers []Transfer
		want      map[string]int
	}{
		{"single_transfer", []string{"a", "b"}, []Transfer{{From: "a", To: "b", Cents: 100}},
			map[string]int{"a": -100, "b": 100}},
		{"chain", []string{"a", "b", "c"},
			[]Transfer{{From: "a", To: "b", Cents: 50}, {From: "b", To: "c", Cents: 20}},
			map[string]int{"a": -50, "b": 30, "c": 20}},
		{"same_pair_same_direction", []string{"a", "b"},
			[]Transfer{{From: "a", To: "b", Cents: 10}, {From: "a", To: "b", Cents: 15}},
			map[string]int{"a": -25, "b": 25}},
		{"no_transfers", []string{"a", "b"}, nil, map[string]int{"a": 0, "b": 0}},
		{"many_accounts", []string{"a", "b", "c", "d"},
			[]Transfer{{From: "a", To: "d", Cents: 5}, {From: "c", To: "b", Cents: 7}},
			map[string]int{"a": -5, "b": 7, "c": -7, "d": 5}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := apply(t, tc.accounts, tc.transfers, noAudit)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ApplyTransfers() = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestApplyTransfersSurvivesOpposingPairs drives two transfers that touch the
// same two accounts in opposite directions. The audit hook holds each of them
// after its first lock until both have arrived, so a lock order that follows
// the transfer direction deadlocks every time rather than once in a hundred
// runs. A correct implementation never gets two goroutines in there at once
// and simply waits out the bound.
func TestApplyTransfersSurvivesOpposingPairs(t *testing.T) {
	accounts := []string{"acct-a", "acct-b"}
	transfers := []Transfer{
		{From: "acct-a", To: "acct-b", Cents: 100},
		{From: "acct-b", To: "acct-a", Cents: 100},
	}

	gate := make(chan struct{})
	var once sync.Once

	var mu sync.Mutex
	inside := 0

	audit := func(Transfer) {
		mu.Lock()
		inside++
		n := inside
		mu.Unlock()

		if n >= 2 {
			once.Do(func() { close(gate) })
		}
		select {
		case <-gate:
		case <-time.After(150 * time.Millisecond):
		}

		mu.Lock()
		inside--
		mu.Unlock()
	}

	got := apply(t, accounts, transfers, audit)
	want := map[string]int{"acct-a": 0, "acct-b": 0}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ApplyTransfers() = %v, want %v", got, want)
	}
}

func TestApplyTransfersHandlesManyOpposingTransfers(t *testing.T) {
	const pairs = 200

	accounts := []string{"x", "y"}
	transfers := make([]Transfer, 0, 2*pairs)
	for i := 0; i < pairs; i++ {
		transfers = append(transfers,
			Transfer{From: "x", To: "y", Cents: 1},
			Transfer{From: "y", To: "x", Cents: 1},
		)
	}

	got := apply(t, accounts, transfers, noAudit)
	want := map[string]int{"x": 0, "y": 0}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ApplyTransfers() over %s transfers = %v, want %v", strconv.Itoa(len(transfers)), got, want)
	}
}
