package shardcollector

import (
	"reflect"
	"testing"
)

func shard(counts ...int) <-chan int {
	ch := make(chan int, len(counts))
	for _, c := range counts {
		ch <- c
	}
	close(ch)
	return ch
}

// collect calls CollectShards and turns a panic into a test failure.
func collect(t *testing.T, shards []<-chan int) (got []int) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("CollectShards panicked: %v", r)
		}
	}()
	return CollectShards(shards)
}

func TestCollectShards(t *testing.T) {
	cases := []struct {
		name   string
		shards []<-chan int
		want   []int
	}{
		{"two_shards", []<-chan int{shard(3), shard(1, 2)}, []int{1, 2, 3}},
		{"single_shard", []<-chan int{shard(5)}, []int{5}},
		{"no_shards", nil, nil},
		{"empty_shards", []<-chan int{shard(), shard()}, nil},
		{"four_shards", []<-chan int{shard(9), shard(2), shard(7), shard(4)}, []int{2, 4, 7, 9}},
		{"duplicate_counts", []<-chan int{shard(1, 1), shard(1)}, []int{1, 1, 1}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := collect(t, tc.shards)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("CollectShards = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNoCountIsLostAcrossManyShards(t *testing.T) {
	var shards []<-chan int
	want := 0
	for i := 1; i <= 20; i++ {
		shards = append(shards, shard(i, i*100))
		want += 2
	}
	if got := collect(t, shards); len(got) != want {
		t.Errorf("collected %d counts, want %d", len(got), want)
	}
}

func TestStreamingShardsAreMergedConcurrently(t *testing.T) {
	a := make(chan int)
	b := make(chan int)
	done := make(chan []int, 1)

	go func() { done <- CollectShards([]<-chan int{a, b}) }()

	// Interleaved unbuffered sends only complete if both shards are read at once.
	a <- 1
	b <- 2
	a <- 3
	close(a)
	b <- 4
	close(b)

	if got := <-done; !reflect.DeepEqual(got, []int{1, 2, 3, 4}) {
		t.Errorf("CollectShards = %v, want [1 2 3 4]", got)
	}
}
