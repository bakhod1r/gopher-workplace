package pubsubfanoutbug

import (
	"errors"
	"sync"
	"testing"
)

func TestPublishDelivers(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("orders")

	n, err := b.Publish("orders", "42")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if n != 1 {
		t.Errorf("delivered = %d, want 1", n)
	}
	if msg := <-s.C; msg != "42" {
		t.Errorf("msg = %q, want 42", msg)
	}
}

func TestFullBufferIsSkipped(t *testing.T) {
	b := NewBroker()
	b.Subscribe("orders")

	for range SubBuffer {
		b.Publish("orders", "fill")
	}

	n, err := b.Publish("orders", "overflow")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if n != 0 {
		t.Errorf("delivered = %d, want 0: a full subscriber is skipped", n)
	}
}

func TestUnsubscribeClosesAndDetaches(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("orders")

	s.Unsubscribe()

	if !s.Closed() {
		t.Error("Closed = false after Unsubscribe")
	}
	if _, ok := <-s.C; ok {
		t.Error("the channel must be closed so a range loop ends")
	}
	if b.Count("orders") != 0 {
		t.Errorf("Count = %d, want 0", b.Count("orders"))
	}
}

func TestUnsubscribeIsIdempotent(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("orders")

	s.Unsubscribe()
	s.Unsubscribe() // must not panic
}

func TestPublishAfterUnsubscribe(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("orders")
	s.Unsubscribe()

	n, err := b.Publish("orders", "x")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if n != 0 {
		t.Errorf("delivered = %d, want 0", n)
	}
}

// The difficulty dial, made deterministic: the hook unsubscribes *after* the
// publisher has snapshotted the subscriber list and before it delivers — the
// exact interleaving that happens when a connection closes mid-broadcast.
func TestUnsubscribeBetweenSnapshotAndDelivery(t *testing.T) {
	b := NewBroker()
	s := b.Subscribe("orders")

	var once sync.Once
	b.SetPreSendHook(func() {
		once.Do(func() { s.Unsubscribe() })
	})

	n, err := b.Publish("orders", "x") // must not panic
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if n != 0 {
		t.Errorf("delivered = %d, want 0: the subscription was gone before delivery", n)
	}
}

func TestSurvivingSubscribersStillReceive(t *testing.T) {
	b := NewBroker()
	doomed := b.Subscribe("orders")
	alive := b.Subscribe("orders")

	var once sync.Once
	b.SetPreSendHook(func() {
		once.Do(func() { doomed.Unsubscribe() })
	})

	n, err := b.Publish("orders", "x")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if n != 1 {
		t.Errorf("delivered = %d, want 1", n)
	}
	if msg := <-alive.C; msg != "x" {
		t.Errorf("surviving subscriber got %q, want x", msg)
	}
}

func TestChurnUnderConcurrentPublishing(t *testing.T) {
	b := NewBroker()

	// Long-lived subscribers that drain, plus a stream of short-lived ones.
	for range 4 {
		s := b.Subscribe("orders")
		go func() {
			for range s.C {
			}
		}()
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for range 2000 {
			b.Publish("orders", "x") // must never panic
		}
	}()
	go func() {
		defer wg.Done()
		for range 2000 {
			b.Subscribe("orders").Unsubscribe()
		}
	}()
	wg.Wait()
}

func TestManyPublishersOneUnsubscriber(t *testing.T) {
	b := NewBroker()
	victim := b.Subscribe("orders")

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 500 {
				b.Publish("orders", "x")
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		victim.Unsubscribe()
	}()
	wg.Wait()
}

func TestCloseWhilePublishing(t *testing.T) {
	b := NewBroker()
	for range 4 {
		b.Subscribe("orders")
	}

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for range 500 {
			b.Publish("orders", "x")
		}
	}()
	go func() {
		defer wg.Done()
		b.Close()
	}()
	wg.Wait()

	if _, err := b.Publish("orders", "x"); !errors.Is(err, ErrClosed) {
		t.Errorf("err = %v, want ErrClosed", err)
	}
}

func TestSubscribeOnClosedBroker(t *testing.T) {
	b := NewBroker()
	b.Close()

	s := b.Subscribe("orders")
	if !s.Closed() {
		t.Error("a late subscription must arrive closed")
	}
	s.Unsubscribe() // must not panic
}
