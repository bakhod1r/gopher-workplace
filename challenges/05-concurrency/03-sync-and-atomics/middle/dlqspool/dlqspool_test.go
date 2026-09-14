package dlqspool

import (
	"strconv"
	"sync"
	"testing"
)

func ids(msgs []Message) []string {
	out := make([]string, len(msgs))
	for i, m := range msgs {
		out[i] = m.ID
	}
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestSpoolPushDrain(t *testing.T) {
	cases := []struct {
		name        string
		capacity    int
		push        []string
		wantLast    bool
		wantDrain   []string
		wantDropped int64
		wantCap     int
	}{
		{"below_capacity", 4, []string{"a", "b"}, true, []string{"a", "b"}, 0, 4},
		{"exactly_full", 3, []string{"a", "b", "c"}, true, []string{"a", "b", "c"}, 0, 3},
		{"one_overwrite", 3, []string{"a", "b", "c", "d"}, false, []string{"b", "c", "d"}, 1, 3},
		{"many_overwrites", 2, []string{"a", "b", "c", "d", "e"}, false, []string{"d", "e"}, 3, 2},
		{"capacity_one", 1, []string{"a", "b", "c"}, false, []string{"c"}, 2, 1},
		{"capacity_clamped", 0, []string{"a", "b"}, false, []string{"b"}, 1, 1},
		{"negative_capacity_clamped", -7, []string{"a"}, true, []string{"a"}, 0, 1},
		{"nothing_pushed", 4, nil, false, []string{}, 0, 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSpool(tc.capacity)
			if got := s.Cap(); got != tc.wantCap {
				t.Fatalf("Cap() = %d, want %d", got, tc.wantCap)
			}
			var ok bool
			for _, id := range tc.push {
				ok = s.Push(Message{ID: id, Reason: "timeout"})
			}
			if len(tc.push) > 0 && ok != tc.wantLast {
				t.Errorf("last Push = %v, want %v", ok, tc.wantLast)
			}
			if got := s.Dropped(); got != tc.wantDropped {
				t.Errorf("Dropped() = %d, want %d", got, tc.wantDropped)
			}
			if got, want := s.Pushed(), int64(len(tc.push)); got != want {
				t.Errorf("Pushed() = %d, want %d", got, want)
			}
			got := s.Drain()
			if !equal(ids(got), tc.wantDrain) {
				t.Errorf("Drain() = %v, want %v", ids(got), tc.wantDrain)
			}
			if n := s.Len(); n != 0 {
				t.Errorf("Len() after Drain = %d, want 0", n)
			}
		})
	}
}

func TestSpoolReuseAfterDrain(t *testing.T) {
	s := NewSpool(2)
	s.Push(Message{ID: "a"})
	s.Push(Message{ID: "b"})
	if got := ids(s.Drain()); !equal(got, []string{"a", "b"}) {
		t.Fatalf("first Drain() = %v", got)
	}
	// The ring must be usable again, in order, after being emptied.
	s.Push(Message{ID: "c"})
	s.Push(Message{ID: "d"})
	s.Push(Message{ID: "e"})
	if got := ids(s.Drain()); !equal(got, []string{"d", "e"}) {
		t.Errorf("second Drain() = %v, want [d e]", got)
	}
	if got := s.Dropped(); got != 1 {
		t.Errorf("Dropped() = %d, want 1", got)
	}
}

func TestSpoolPreservesReason(t *testing.T) {
	s := NewSpool(2)
	s.Push(Message{ID: "a", Reason: "upstream 503"})
	got := s.Drain()
	if len(got) != 1 || got[0].Reason != "upstream 503" {
		t.Errorf("Drain() = %+v, want one message with its Reason intact", got)
	}
}

// TestSpoolConcurrentPushes floods the spool from many consumers at once. The
// ring must stay exactly at capacity, and every message offered must be
// accounted for as either held or dropped.
func TestSpoolConcurrentPushes(t *testing.T) {
	const capacity, workers, perWorker = 8, 40, 25
	s := NewSpool(capacity)

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWorker; i++ {
				s.Push(Message{ID: "w" + strconv.Itoa(w) + "-" + strconv.Itoa(i), Reason: "failed"})
			}
		}(w)
	}
	close(start)
	wg.Wait()

	total := int64(workers * perWorker)
	if got := s.Pushed(); got != total {
		t.Errorf("Pushed() = %d, want %d", got, total)
	}
	if got := s.Len(); got != capacity {
		t.Errorf("Len() = %d, want exactly %d", got, capacity)
	}
	if got, want := s.Dropped(), total-int64(capacity); got != want {
		t.Errorf("Dropped() = %d, want %d", got, want)
	}

	drained := s.Drain()
	if len(drained) != capacity {
		t.Fatalf("Drain() returned %d messages, want %d", len(drained), capacity)
	}
	seen := make(map[string]bool, capacity)
	for _, m := range drained {
		if m.ID == "" {
			t.Error("drained a zero-value message — the ring index arithmetic is wrong")
		}
		if seen[m.ID] {
			t.Errorf("message %q appears twice in the spool", m.ID)
		}
		seen[m.ID] = true
	}
}

// TestSpoolConcurrentPushAndDrain runs operators draining while consumers push.
func TestSpoolConcurrentPushAndDrain(t *testing.T) {
	const capacity, writers, drainers, perWriter = 4, 16, 4, 50
	s := NewSpool(capacity)

	start := make(chan struct{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	collected := 0

	wg.Add(writers + drainers)
	for w := 0; w < writers; w++ {
		go func(w int) {
			defer wg.Done()
			<-start
			for i := 0; i < perWriter; i++ {
				s.Push(Message{ID: "w" + strconv.Itoa(w) + "-" + strconv.Itoa(i)})
			}
		}(w)
	}
	for d := 0; d < drainers; d++ {
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 25; i++ {
				batch := s.Drain()
				if len(batch) > capacity {
					t.Errorf("Drain() returned %d messages, exceeds capacity %d", len(batch), capacity)
					return
				}
				mu.Lock()
				collected += len(batch)
				mu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()

	if got := s.Pushed(); got != int64(writers*perWriter) {
		t.Errorf("Pushed() = %d, want %d", got, writers*perWriter)
	}
	mu.Lock()
	total := int64(collected) + int64(s.Len()) + s.Dropped()
	mu.Unlock()
	if total != s.Pushed() {
		t.Errorf("drained(%d) + held(%d) + dropped(%d) = %d, want Pushed() = %d",
			collected, s.Len(), s.Dropped(), total, s.Pushed())
	}
}
