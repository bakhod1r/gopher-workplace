package tokengate

import (
	"reflect"
	"testing"
)

func bucket(n int) chan struct{} {
	ch := make(chan struct{}, 8)
	for i := 0; i < n; i++ {
		ch <- struct{}{}
	}
	return ch
}

func TestAdmitRequests(t *testing.T) {
	cases := []struct {
		name          string
		tokens        int
		requests      []string
		wantAdmitted  []string
		wantThrottled []string
	}{
		{"partial_budget", 2, []string{"r1", "r2", "r3"}, []string{"r1", "r2"}, []string{"r3"}},
		{"empty_bucket", 0, []string{"r1", "r2"}, nil, []string{"r1", "r2"}},
		{"budget_to_spare", 5, []string{"r1"}, []string{"r1"}, nil},
		{"exact_budget", 3, []string{"a", "b", "c"}, []string{"a", "b", "c"}, nil},
		{"no_requests", 4, nil, nil, nil},
		{"single_token_many_requests", 1, []string{"a", "b", "c", "d"}, []string{"a"}, []string{"b", "c", "d"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			admitted, throttled := AdmitRequests(bucket(tc.tokens), tc.requests)
			if !reflect.DeepEqual(admitted, tc.wantAdmitted) {
				t.Errorf("admitted = %v, want %v", admitted, tc.wantAdmitted)
			}
			if !reflect.DeepEqual(throttled, tc.wantThrottled) {
				t.Errorf("throttled = %v, want %v", throttled, tc.wantThrottled)
			}
		})
	}
}

func TestTokensAreSpent(t *testing.T) {
	b := bucket(3)
	AdmitRequests(b, []string{"a", "b"})
	if len(b) != 1 {
		t.Errorf("remaining tokens = %d, want 1", len(b))
	}
}

func TestGateNeverBlocks(t *testing.T) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		AdmitRequests(bucket(0), []string{"a", "b", "c"})
	}()
	<-done // a blocking implementation would hang here and trip the test timeout
}

func TestEveryRequestIsAccountedFor(t *testing.T) {
	reqs := []string{"a", "b", "c", "d", "e"}
	admitted, throttled := AdmitRequests(bucket(2), reqs)
	if len(admitted)+len(throttled) != len(reqs) {
		t.Fatalf("admitted %v + throttled %v does not cover %v", admitted, throttled, reqs)
	}
}
