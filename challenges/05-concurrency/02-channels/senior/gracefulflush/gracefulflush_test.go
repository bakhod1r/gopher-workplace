package gracefulflush

import (
	"reflect"
	"testing"
)

func stream(offsets ...int) <-chan int {
	ch := make(chan int, len(offsets))
	for _, o := range offsets {
		ch <- o
	}
	close(ch)
	return ch
}

func TestCommitOffsets(t *testing.T) {
	cases := []struct {
		name    string
		offsets []int
		every   int
		want    []int
	}{
		{"partial_tail", []int{1, 2, 3}, 2, []int{2, 3}},
		{"exact_multiple", []int{1, 2}, 2, []int{2}},
		{"fewer_than_every", []int{1}, 5, []int{1}},
		{"every_one", []int{1, 2, 3}, 1, []int{1, 2, 3}},
		{"every_zero_means_one", []int{7, 8}, 0, []int{7, 8}},
		{"empty_stream", nil, 3, nil},
		{"long_tail", []int{1, 2, 3, 4, 5}, 3, []int{3, 5}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := CommitOffsets(stream(tc.offsets...), tc.every, make(chan struct{}))
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("CommitOffsets = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNewestOffsetIsAlwaysCommitted(t *testing.T) {
	for _, every := range []int{2, 3, 4, 7} {
		got := CommitOffsets(stream(1, 2, 3, 4, 5, 6, 7, 8, 9), every, make(chan struct{}))
		if len(got) == 0 {
			t.Fatalf("every %d: nothing was committed", every)
		}
		if last := got[len(got)-1]; last != 9 {
			t.Errorf("every %d: last commit = %d, want the newest offset 9", every, last)
		}
	}
}

func TestStopCommitsThePendingOffset(t *testing.T) {
	offsets := make(chan int)
	stop := make(chan struct{})
	done := make(chan []int, 1)

	go func() { done <- CommitOffsets(offsets, 5, stop) }()

	offsets <- 10
	offsets <- 11
	close(stop)

	if got := <-done; !reflect.DeepEqual(got, []int{11}) {
		t.Errorf("CommitOffsets = %v, want [11]", got)
	}
}

func TestNothingPendingCommitsNothingExtra(t *testing.T) {
	got := CommitOffsets(stream(1, 2, 3, 4), 2, make(chan struct{}))
	if !reflect.DeepEqual(got, []int{2, 4}) {
		t.Errorf("CommitOffsets = %v, want [2 4]", got)
	}
}
