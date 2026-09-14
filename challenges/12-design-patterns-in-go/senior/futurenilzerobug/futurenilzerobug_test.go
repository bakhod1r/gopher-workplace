package futurenilzerobug

import (
	"errors"
	"testing"
	"time"
)

var errBoom = errors.New("boom")

// getWithin runs f.Get in a goroutine and fails the test if it has not returned
// within d — a future that blocks forever would otherwise hang the suite.
func getWithin(t *testing.T, f *Future, d time.Duration) (string, error) {
	t.Helper()

	type result struct {
		val string
		err error
	}
	ch := make(chan result, 1)
	go func() {
		v, err := f.Get()
		ch <- result{v, err}
	}()

	select {
	case r := <-ch:
		return r.val, r.err
	case <-time.After(d):
		t.Fatal("Get did not return: the future never released its waiters")
		return "", nil
	}
}

func TestNewResolveGet(t *testing.T) {
	f := New()
	f.Resolve("ok", nil)

	v, err := getWithin(t, f, time.Second)
	if v != "ok" || err != nil {
		t.Errorf("Get = (%q, %v), want (\"ok\", nil)", v, err)
	}
}

func TestZeroValueResolveGet(t *testing.T) {
	var f Future

	if !f.Resolve("ok", nil) {
		t.Fatal("Resolve on a zero-value future = false, want true")
	}

	v, err := getWithin(t, &f, time.Second)
	if v != "ok" || err != nil {
		t.Errorf("Get = (%q, %v), want (\"ok\", nil)", v, err)
	}
}

func TestZeroValueInsideAStruct(t *testing.T) {
	// The shape that produces zero-value futures in real code.
	type job struct {
		ID     string
		Result Future
	}
	j := &job{ID: "j-1"}

	go func() {
		time.Sleep(10 * time.Millisecond)
		j.Result.Resolve("done", nil)
	}()

	v, err := getWithin(t, &j.Result, time.Second)
	if v != "done" || err != nil {
		t.Errorf("Get = (%q, %v), want (\"done\", nil)", v, err)
	}
}

func TestZeroValueGetBlocksUntilResolved(t *testing.T) {
	var f Future

	got := make(chan string, 1)
	go func() {
		v, _ := f.Get()
		got <- v
	}()

	select {
	case v := <-got:
		t.Fatalf("Get returned %q before Resolve", v)
	case <-time.After(20 * time.Millisecond):
	}

	f.Resolve("late", nil)

	select {
	case v := <-got:
		if v != "late" {
			t.Errorf("Get = %q, want late", v)
		}
	case <-time.After(time.Second):
		t.Fatal("Get did not wake after Resolve")
	}
}

func TestZeroValueWait(t *testing.T) {
	var f Future

	ch := f.Wait()
	if ch == nil {
		t.Fatal("Wait returned a nil channel: a select on it blocks forever")
	}

	select {
	case <-ch:
		t.Fatal("the wait channel is closed before resolution")
	case <-time.After(20 * time.Millisecond):
	}

	f.Resolve("ok", nil)

	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Error("the wait channel was not closed on resolution")
	}
}

func TestWaitIsTheSameChannelAcrossCalls(t *testing.T) {
	var f Future

	first, second := f.Wait(), f.Wait()
	f.Resolve("ok", nil)

	for i, ch := range []<-chan struct{}{first, second} {
		select {
		case <-ch:
		case <-time.After(time.Second):
			t.Errorf("waiter %d was never released: each call handed out a different channel", i)
		}
	}
}

func TestManyWaitersOnAZeroValueFuture(t *testing.T) {
	var f Future

	done := make(chan string, 8)
	for range cap(done) {
		go func() {
			v, _ := f.Get()
			done <- v
		}()
	}

	f.Resolve("v", nil)

	for i := range cap(done) {
		select {
		case v := <-done:
			if v != "v" {
				t.Errorf("waiter %d got %q, want v", i, v)
			}
		case <-time.After(time.Second):
			t.Fatalf("waiter %d never woke", i)
		}
	}
}

func TestSecondResolveIsIgnored(t *testing.T) {
	var f Future

	if !f.Resolve("first", nil) {
		t.Fatal("first Resolve = false, want true")
	}
	if f.Resolve("second", errBoom) {
		t.Error("second Resolve = true, want false")
	}

	v, err := getWithin(t, &f, time.Second)
	if v != "first" || err != nil {
		t.Errorf("Get = (%q, %v), want (\"first\", nil)", v, err)
	}
}

func TestErrorTravelsWithTheValue(t *testing.T) {
	var f Future
	f.Resolve("partial", errBoom)

	v, err := getWithin(t, &f, time.Second)
	if v != "partial" || !errors.Is(err, errBoom) {
		t.Errorf("Get = (%q, %v), want (\"partial\", errBoom)", v, err)
	}
}

func TestDoneAndTryGetOnAZeroValueFuture(t *testing.T) {
	var f Future

	if f.Done() {
		t.Error("Done = true before Resolve")
	}
	if _, _, ok := f.TryGet(); ok {
		t.Error("TryGet ok = true before Resolve")
	}

	f.Resolve("ok", nil)

	if !f.Done() {
		t.Error("Done = false after Resolve")
	}
	v, err, ok := f.TryGet()
	if !ok || v != "ok" || err != nil {
		t.Errorf("TryGet = (%q, %v, %v), want (\"ok\", nil, true)", v, err, ok)
	}
}

func TestGetIsRepeatable(t *testing.T) {
	var f Future
	f.Resolve("ok", errBoom)

	for i := range 3 {
		v, err := getWithin(t, &f, time.Second)
		if v != "ok" || !errors.Is(err, errBoom) {
			t.Fatalf("Get #%d = (%q, %v), want (\"ok\", errBoom)", i, v, err)
		}
	}
}

func TestGo(t *testing.T) {
	f := Go(func() (string, error) { return "computed", nil })

	v, err := getWithin(t, f, time.Second)
	if v != "computed" || err != nil {
		t.Errorf("Get = (%q, %v), want (\"computed\", nil)", v, err)
	}
}
