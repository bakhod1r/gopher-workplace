package subscriberfanout

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestTopicSubscribePublish(t *testing.T) {
	cases := []struct {
		name            string
		subscribers     int
		unsubscribeNth  int // 1-based; 0 means none
		wantDelivered   int
		wantSubscribers int
	}{
		{"no_subscribers", 0, 0, 0, 0},
		{"one_subscriber", 1, 0, 1, 1},
		{"three_subscribers", 3, 0, 3, 3},
		{"after_unsubscribe", 3, 2, 2, 2},
		{"unsubscribe_only_one", 1, 1, 0, 0},
		{"many_subscribers", 10, 0, 10, 10},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tp := NewTopic()
			var hits atomic.Int64
			ids := make([]int64, 0, tc.subscribers)
			for i := 0; i < tc.subscribers; i++ {
				id := tp.Subscribe(func(string) { hits.Add(1) })
				if id == 0 {
					t.Fatalf("Subscribe() #%d returned id 0", i)
				}
				ids = append(ids, id)
			}
			if tc.unsubscribeNth > 0 {
				if !tp.Unsubscribe(ids[tc.unsubscribeNth-1]) {
					t.Fatalf("Unsubscribe(%d) = false, want true", ids[tc.unsubscribeNth-1])
				}
			}

			got := tp.Publish("order.created")
			if got != tc.wantDelivered {
				t.Errorf("Publish() = %d, want %d", got, tc.wantDelivered)
			}
			if n := hits.Load(); n != int64(tc.wantDelivered) {
				t.Errorf("%d handlers ran, want %d", n, tc.wantDelivered)
			}
			if n := tp.Subscribers(); n != tc.wantSubscribers {
				t.Errorf("Subscribers() = %d, want %d", n, tc.wantSubscribers)
			}
			if n := tp.Published(); n != 1 {
				t.Errorf("Published() = %d, want 1", n)
			}
			if n := tp.Delivered(); n != int64(tc.wantDelivered) {
				t.Errorf("Delivered() = %d, want %d", n, tc.wantDelivered)
			}
		})
	}
}

func TestTopicHandlerReceivesMessage(t *testing.T) {
	tp := NewTopic()
	var mu sync.Mutex
	var seen []string
	tp.Subscribe(func(m string) {
		mu.Lock()
		defer mu.Unlock()
		seen = append(seen, m)
	})
	tp.Publish("a")
	tp.Publish("b")

	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 2 || seen[0] != "a" || seen[1] != "b" {
		t.Errorf("handler saw %v, want [a b]", seen)
	}
}

func TestTopicUnsubscribeSemantics(t *testing.T) {
	tp := NewTopic()
	if tp.Unsubscribe(99) {
		t.Error("Unsubscribe on an unknown id = true, want false")
	}
	if got := tp.Subscribe(nil); got != 0 {
		t.Errorf("Subscribe(nil) = %d, want 0", got)
	}
	if got := tp.Subscribers(); got != 0 {
		t.Errorf("Subscribers() = %d, want 0", got)
	}

	id := tp.Subscribe(func(string) {})
	if !tp.Unsubscribe(id) {
		t.Error("first Unsubscribe = false, want true")
	}
	if tp.Unsubscribe(id) {
		t.Error("second Unsubscribe = true, want false")
	}

	a := tp.Subscribe(func(string) {})
	b := tp.Subscribe(func(string) {})
	if a == b {
		t.Errorf("Subscribe returned the same id twice: %d", a)
	}
	ids := tp.IDs()
	if len(ids) != 2 || ids[0] >= ids[1] {
		t.Errorf("IDs() = %v, want two ascending ids", ids)
	}
}

// TestTopicHandlerMaySubscribe checks handlers run with no lock held: a
// handler that touches the topic must not deadlock.
func TestTopicHandlerMaySubscribe(t *testing.T) {
	tp := NewTopic()
	var added atomic.Int64

	tp.Subscribe(func(m string) {
		if added.Add(1) == 1 {
			// Reentrant use of the topic — legal only if Publish holds no lock.
			tp.Subscribe(func(string) {})
			tp.Subscribers()
		}
	})

	if got := tp.Publish("evt"); got != 1 {
		t.Errorf("Publish() = %d, want 1", got)
	}
	if got := tp.Subscribers(); got != 2 {
		t.Errorf("Subscribers() = %d, want 2", got)
	}
	// The subscriber added during delivery receives the next message.
	if got := tp.Publish("evt"); got != 2 {
		t.Errorf("second Publish() = %d, want 2", got)
	}
}

// TestTopicConcurrentPublish has many publishers fan out to a stable
// subscriber set; every handler must run for every message exactly once.
func TestTopicConcurrentPublish(t *testing.T) {
	const subscribers, publishers, perPublisher = 8, 16, 30
	tp := NewTopic()

	var hits atomic.Int64
	for i := 0; i < subscribers; i++ {
		tp.Subscribe(func(string) { hits.Add(1) })
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(publishers)
	for p := 0; p < publishers; p++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < perPublisher; i++ {
				if got := tp.Publish("evt"); got != subscribers {
					t.Errorf("Publish() = %d, want %d", got, subscribers)
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()

	want := int64(subscribers * publishers * perPublisher)
	if got := hits.Load(); got != want {
		t.Errorf("%d handler runs, want %d", got, want)
	}
	if got := tp.Delivered(); got != want {
		t.Errorf("Delivered() = %d, want %d", got, want)
	}
	if got, wantPub := tp.Published(), int64(publishers*perPublisher); got != wantPub {
		t.Errorf("Published() = %d, want %d", got, wantPub)
	}
}

// TestTopicChurnDuringPublish subscribes and unsubscribes while publishing.
func TestTopicChurnDuringPublish(t *testing.T) {
	const churners, publishers = 8, 8
	tp := NewTopic()

	stable := tp.Subscribe(func(string) {})
	var stableHits atomic.Int64
	tp.Unsubscribe(stable)
	stable = tp.Subscribe(func(string) { stableHits.Add(1) })

	start := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(churners)
	for c := 0; c < churners; c++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 40; i++ {
				id := tp.Subscribe(func(string) {})
				if !tp.Unsubscribe(id) {
					t.Errorf("Unsubscribe(%d) = false, want true", id)
					return
				}
			}
		}()
	}

	var published atomic.Int64
	wg.Add(publishers)
	for p := 0; p < publishers; p++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 40; i++ {
				n := tp.Publish("evt")
				if n < 1 {
					t.Errorf("Publish() = %d, want at least the stable subscriber", n)
					return
				}
				published.Add(1)
			}
		}()
	}

	close(start)
	wg.Wait()

	if got := tp.Subscribers(); got != 1 {
		t.Errorf("Subscribers() = %d, want 1 (only the stable one left)", got)
	}
	if got, want := stableHits.Load(), published.Load(); got != want {
		t.Errorf("the stable subscriber ran %d times, want %d", got, want)
	}
	if !tp.Unsubscribe(stable) {
		t.Error("Unsubscribe(stable) = false, want true")
	}
}
