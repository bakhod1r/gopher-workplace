package tradeledger

import (
	"reflect"
	"testing"
)

func feed(seq ...int) <-chan int {
	ch := make(chan int, len(seq))
	for _, n := range seq {
		ch <- n
	}
	close(ch)
	return ch
}

func drain(ch <-chan int) []int {
	var got []int
	for n := range ch {
		got = append(got, n)
	}
	return got
}

func TestMergeTradeFeeds(t *testing.T) {
	cases := []struct {
		name       string
		east, west []int
		want       []int
	}{
		{"interleaved", []int{1, 4, 9}, []int{2, 3}, []int{1, 2, 3, 4, 9}},
		{"west_empty", []int{1, 2}, nil, []int{1, 2}},
		{"east_empty", nil, []int{7, 8}, []int{7, 8}},
		{"both_empty", nil, nil, nil},
		{"duplicates_kept", []int{5}, []int{5}, []int{5, 5}},
		{"disjoint_ranges", []int{1, 2, 3}, []int{10, 11}, []int{1, 2, 3, 10, 11}},
		{"west_leads", []int{100}, []int{1, 2, 3}, []int{1, 2, 3, 100}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := drain(MergeTradeFeeds(feed(tc.east...), feed(tc.west...)))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("merged = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestOutputIsClosed(t *testing.T) {
	out := MergeTradeFeeds(feed(1), feed(2))
	drain(out)
	if _, ok := <-out; ok {
		t.Error("output channel was not closed after both feeds drained")
	}
}

func TestStreamingFeedsDoNotDeadlock(t *testing.T) {
	east := make(chan int)
	west := make(chan int)
	out := MergeTradeFeeds(east, west)

	go func() {
		for i := 1; i <= 100; i += 2 {
			east <- i
		}
		close(east)
	}()
	go func() {
		for i := 2; i <= 100; i += 2 {
			west <- i
		}
		close(west)
	}()

	got := drain(out)
	if len(got) != 100 {
		t.Fatalf("len = %d, want 100", len(got))
	}
	for i, n := range got {
		if n != i+1 {
			t.Fatalf("merged[%d] = %d, want %d", i, n, i+1)
		}
	}
}
