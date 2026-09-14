package pricecoalesce

import (
	"reflect"
	"testing"
)

func quotes(cents ...int) []Quote {
	var qs []Quote
	for _, c := range cents {
		qs = append(qs, Quote{Symbol: "ACME", Cents: c})
	}
	return qs
}

func feed(qs ...Quote) <-chan Quote {
	ch := make(chan Quote, len(qs))
	for _, q := range qs {
		ch <- q
	}
	close(ch)
	return ch
}

func drain(ch <-chan Quote) []Quote {
	var got []Quote
	for q := range ch {
		got = append(got, q)
	}
	return got
}

// isSubsequence reports whether got appears inside want in order.
func isSubsequence(got, want []Quote) bool {
	i := 0
	for _, q := range want {
		if i < len(got) && got[i] == q {
			i++
		}
	}
	return i == len(got)
}

func TestCoalesceQuotesKeepsASubsequenceEndingInTheLastTick(t *testing.T) {
	cases := []struct {
		name string
		in   []Quote
	}{
		{"single_tick", quotes(100)},
		{"two_ticks", quotes(100, 101)},
		{"empty_feed", nil},
		{"rising_prices", quotes(1, 2, 3, 4, 5)},
		{"long_burst", quotes(10, 20, 30, 40, 50, 60, 70, 80, 90, 100)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := drain(CoalesceQuotes(feed(tc.in...)))

			if len(tc.in) == 0 {
				if got != nil {
					t.Fatalf("got %v, want nothing", got)
				}
				return
			}
			if !isSubsequence(got, tc.in) {
				t.Errorf("got %v, which is not an in-order subsequence of %v", got, tc.in)
			}
			if len(got) == 0 {
				t.Fatal("got nothing, want at least the final tick")
			}
			if last := got[len(got)-1]; last != tc.in[len(tc.in)-1] {
				t.Errorf("last delivered = %v, want the final tick %v", last, tc.in[len(tc.in)-1])
			}
		})
	}
}

func TestStaleTicksAreDroppedForASlowConsumer(t *testing.T) {
	in := make(chan Quote)
	out := CoalesceQuotes(in)

	// Nobody is receiving from out, so the coalescer can only take from in:
	// the first two ticks are superseded before anyone sees them.
	in <- Quote{"ACME", 1}
	in <- Quote{"ACME", 2}
	in <- Quote{"ACME", 3}
	close(in)

	if got := drain(out); !reflect.DeepEqual(got, []Quote{{"ACME", 3}}) {
		t.Errorf("got %v, want only the newest tick [{ACME 3}]", got)
	}
}

func TestFastConsumerSeesEveryTick(t *testing.T) {
	in := make(chan Quote)
	out := CoalesceQuotes(in)

	for i := 1; i <= 3; i++ {
		in <- Quote{"ACME", i}
		if got := <-out; got.Cents != i {
			t.Fatalf("tick %d = %v, want cents %d", i, got, i)
		}
	}
	close(in)

	if _, ok := <-out; ok {
		t.Error("output channel was not closed after the feed ended")
	}
}

func TestOutputIsClosed(t *testing.T) {
	out := CoalesceQuotes(feed(quotes(1, 2)...))
	drain(out)
	if _, ok := <-out; ok {
		t.Error("output channel was not closed")
	}
}

func TestNoTickIsDeliveredTwice(t *testing.T) {
	got := drain(CoalesceQuotes(feed(quotes(1, 2, 3, 4, 5, 6, 7, 8)...)))
	seen := make(map[int]bool)
	for _, q := range got {
		if seen[q.Cents] {
			t.Fatalf("tick %v delivered twice", q)
		}
		seen[q.Cents] = true
	}
}
