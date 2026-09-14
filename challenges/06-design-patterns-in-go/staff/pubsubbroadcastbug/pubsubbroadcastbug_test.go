package pubsubbroadcastbug

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPublishRunsEveryHandler(t *testing.T) {
	b := NewBroker()

	var calls atomic.Int64
	for range 3 {
		b.Subscribe("events", func(string) { calls.Add(1) })
	}

	n, err := b.Publish("events", "x")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if n != 3 {
		t.Errorf("delivered = %d, want 3", n)
	}
	if got := calls.Load(); got != 3 {
		t.Errorf("handlers ran %d times, want 3", got)
	}
}

func TestPublishPassesTheMessage(t *testing.T) {
	b := NewBroker()

	var mu sync.Mutex
	var got []string
	b.Subscribe("events", func(msg string) {
		mu.Lock()
		got = append(got, msg)
		mu.Unlock()
	})

	b.Publish("events", "hello")

	mu.Lock()
	defer mu.Unlock()
	if len(got) != 1 || got[0] != "hello" {
		t.Errorf("handler saw %v, want [hello]", got)
	}
}

func TestPublishWaitsForEveryHandler(t *testing.T) {
	b := NewBroker()

	var done atomic.Int64
	for range 4 {
		b.Subscribe("events", func(string) {
			time.Sleep(20 * time.Millisecond)
			done.Add(1)
		})
	}

	b.Publish("events", "x")

	if got := done.Load(); got != 4 {
		t.Errorf("%d handlers had finished when Publish returned, want 4", got)
	}
}

func TestPublishToUnknownTopic(t *testing.T) {
	b := NewBroker()
	b.Subscribe("events", func(string) {})

	n, err := b.Publish("other", "x")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if n != 0 {
		t.Errorf("delivered = %d, want 0", n)
	}
}

func TestTopicsAreIsolated(t *testing.T) {
	b := NewBroker()

	var events, audit atomic.Int64
	b.Subscribe("events", func(string) { events.Add(1) })
	b.Subscribe("audit", func(string) { audit.Add(1) })

	b.Publish("events", "x")

	if events.Load() != 1 || audit.Load() != 0 {
		t.Errorf("events=%d audit=%d, want 1/0", events.Load(), audit.Load())
	}
}

func TestUnsubscribe(t *testing.T) {
	b := NewBroker()
	var calls atomic.Int64
	s := b.Subscribe("events", func(string) { calls.Add(1) })

	if !b.Unsubscribe(s) {
		t.Error("Unsubscribe = false, want true")
	}
	if b.Unsubscribe(s) {
		t.Error("second Unsubscribe = true, want false")
	}

	b.Publish("events", "x")
	if calls.Load() != 0 {
		t.Errorf("handler ran %d times after unsubscribing", calls.Load())
	}
	if b.Count("events") != 0 {
		t.Errorf("Count = %d, want 0", b.Count("events"))
	}
}

func TestPublishAfterClose(t *testing.T) {
	b := NewBroker()
	b.Subscribe("events", func(string) {})
	b.Close()

	n, err := b.Publish("events", "x")
	if !errors.Is(err, ErrClosed) {
		t.Errorf("err = %v, want ErrClosed", err)
	}
	if n != 0 {
		t.Errorf("delivered = %d, want 0", n)
	}
}

// The difficulty dial: a broadcast to N handlers must cost about one handler's
// time, not N of them.
func TestBroadcastCostIsNotTheSumOfHandlers(t *testing.T) {
	const (
		subscribers = 8
		handlerTime = 50 * time.Millisecond
		ceiling     = 4 * handlerTime // generous: serial would be 8x
	)

	b := NewBroker()
	for range subscribers {
		b.Subscribe("events", func(string) { time.Sleep(handlerTime) })
	}

	start := time.Now()
	n, err := b.Publish("events", "x")
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if n != subscribers {
		t.Fatalf("delivered = %d, want %d", n, subscribers)
	}
	if elapsed > ceiling {
		t.Errorf("Publish to %d handlers took %v, want at most %v: handlers are independent and must run concurrently",
			subscribers, elapsed, ceiling)
	}
}

// The other half of the dial: user code must not run while the broker's lock is
// held, or one slow handler freezes every other operation.
func TestSlowHandlerDoesNotBlockTheBroker(t *testing.T) {
	b := NewBroker()

	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	b.Subscribe("events", func(string) {
		once.Do(func() { close(entered) })
		<-release
	})

	done := make(chan struct{})
	go func() {
		defer close(done)
		b.Publish("events", "x")
	}()

	<-entered // a handler is running

	changed := make(chan int, 1)
	go func() {
		b.Subscribe("other", func(string) {})
		changed <- b.Count("other")
	}()

	select {
	case got := <-changed:
		if got != 1 {
			t.Errorf("Count = %d, want 1", got)
		}
	case <-time.After(2 * time.Second):
		t.Error("Subscribe blocked while a handler was running: the lock must not be held during delivery")
	}

	close(release)
	<-done
}

func TestConcurrentPublishers(t *testing.T) {
	b := NewBroker()

	var calls atomic.Int64
	for range 4 {
		b.Subscribe("events", func(string) { calls.Add(1) })
	}

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b.Publish("events", "x")
		}()
	}
	wg.Wait()

	if got := calls.Load(); got != 32 {
		t.Errorf("handlers ran %d times, want 32", got)
	}
}

func TestUnsubscribeDuringPublishIsSafe(t *testing.T) {
	b := NewBroker()

	subs := make([]*Sub, 0, 8)
	for range 8 {
		subs = append(subs, b.Subscribe("events", func(string) {
			time.Sleep(time.Millisecond)
		}))
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for range 20 {
			b.Publish("events", "x")
		}
	}()
	go func() {
		defer wg.Done()
		for _, s := range subs {
			b.Unsubscribe(s)
		}
	}()
	wg.Wait()
}
