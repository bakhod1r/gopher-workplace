package futuredoubleresolvebug

import (
	"errors"
	"sync"
	"testing"
	"time"
)

var (
	errBoom  = errors.New("boom")
	errOther = errors.New("other")
)

func TestResolveThenGet(t *testing.T) {
	f := New()

	if !f.Resolve("ok", nil) {
		t.Fatal("Resolve = false, want true")
	}

	v, err := f.Get()
	if v != "ok" || err != nil {
		t.Errorf("Get = (%q, %v), want (\"ok\", nil)", v, err)
	}
}

func TestSecondResolveIsIgnored(t *testing.T) {
	f := New()
	f.Resolve("ok", nil)

	if f.Resolve("later", errBoom) {
		t.Error("second Resolve = true, want false")
	}

	v, err := f.Get()
	if v != "ok" || err != nil {
		t.Errorf("Get = (%q, %v), want (\"ok\", nil)", v, err)
	}
}

func TestResolveToEmptyValue(t *testing.T) {
	f := New()

	if !f.Resolve("", nil) {
		t.Fatal("Resolve(\"\", nil) = false, want true: the zero value is a legitimate result")
	}
	if !f.Done() {
		t.Error("Done = false after resolving to the zero value")
	}

	v, err := f.Get()
	if v != "" || err != nil {
		t.Errorf("Get = (%q, %v), want (\"\", nil)", v, err)
	}
}

func TestSecondResolveAfterAnEmptyResolution(t *testing.T) {
	f := New()
	f.Resolve("", nil)

	if f.Resolve("late", nil) {
		t.Error("second Resolve = true, want false")
	}

	v, _ := f.Get()
	if v != "" {
		t.Errorf("Get = %q, want \"\": the first resolution wins even when it is empty", v)
	}
}

func TestResolveErrorOnly(t *testing.T) {
	f := New()
	f.Resolve("", errBoom)

	if f.Resolve("", errOther) {
		t.Error("second Resolve = true, want false")
	}

	v, err := f.Get()
	if v != "" || !errors.Is(err, errBoom) {
		t.Errorf("Get = (%q, %v), want (\"\", errBoom)", v, err)
	}
}

func TestManyResolvesHaveOneWinner(t *testing.T) {
	f := New()

	won := 0
	for i := range 5 {
		if f.Resolve("", nil) {
			won++
		}
		_ = i
	}

	if won != 1 {
		t.Errorf("%d resolvers reported success, want 1", won)
	}
}

func TestConcurrentResolveHasOneWinner(t *testing.T) {
	f := New()

	var wg sync.WaitGroup
	wins := make([]bool, 8)
	for i := range wins {
		wg.Add(1)
		go func() {
			defer wg.Done()
			wins[i] = f.Resolve("", nil)
		}()
	}
	wg.Wait()

	won := 0
	for _, w := range wins {
		if w {
			won++
		}
	}
	if won != 1 {
		t.Errorf("%d resolvers reported success, want exactly 1", won)
	}
}

func TestRaceResolvesOnce(t *testing.T) {
	f := New()

	Race(f,
		func() (string, error) { return "", nil },
		func() (string, error) { time.Sleep(5 * time.Millisecond); return "slow", nil },
		func() (string, error) { time.Sleep(10 * time.Millisecond); return "slower", errBoom },
	)

	select {
	case <-f.Wait():
	case <-time.After(time.Second):
		t.Fatal("the future never resolved")
	}

	first, _ := f.Get()
	time.Sleep(30 * time.Millisecond) // let the losers arrive

	if !f.Done() {
		t.Error("Done = false after the race")
	}
	if v, _ := f.Get(); v != first {
		t.Errorf("value changed from %q to %q after the losers resolved", first, v)
	}
}

func TestWaitersWakeExactlyOnce(t *testing.T) {
	f := New()

	woke := make(chan string, 4)
	for range cap(woke) {
		go func() {
			v, _ := f.Get()
			woke <- v
		}()
	}

	f.Resolve("", nil)
	f.Resolve("second", nil)

	for i := range cap(woke) {
		select {
		case v := <-woke:
			if v != "" {
				t.Errorf("waiter %d got %q, want the first resolution", i, v)
			}
		case <-time.After(time.Second):
			t.Fatalf("waiter %d never woke", i)
		}
	}
}

func TestDone(t *testing.T) {
	f := New()

	if f.Done() {
		t.Error("Done = true before Resolve")
	}
	f.Resolve("ok", nil)
	if !f.Done() {
		t.Error("Done = false after Resolve")
	}
}

func TestGetIsRepeatable(t *testing.T) {
	f := New()
	f.Resolve("ok", errBoom)

	for i := range 3 {
		v, err := f.Get()
		if v != "ok" || !errors.Is(err, errBoom) {
			t.Fatalf("Get #%d = (%q, %v), want (\"ok\", errBoom)", i, v, err)
		}
	}
}
