package oncebootstrap

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 3 * time.Second

func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

var errUnreachable = errors.New("config service not reachable yet")

// dialer fails the first failures attempts, then succeeds, counting every call.
type dialer struct {
	failures int64
	calls    atomic.Int64
}

func (d *dialer) dial() (*Client, error) {
	n := d.calls.Add(1)
	runtime.Gosched()
	if n <= d.failures {
		return nil, errUnreachable
	}
	return &Client{Endpoint: "config:443"}, nil
}

func TestFailedBootstrapIsRetried(t *testing.T) {
	d := &dialer{failures: 2}
	var b Bootstrapper

	for attempt := 1; attempt <= 2; attempt++ {
		c, err := b.Get(d.dial)
		if !errors.Is(err, errUnreachable) {
			t.Fatalf("attempt %d: err = %v, want %v", attempt, err, errUnreachable)
		}
		if c != nil {
			t.Fatalf("attempt %d: got a client alongside an error", attempt)
		}
	}

	c, err := b.Get(d.dial)
	if err != nil {
		t.Fatalf("third attempt: err = %v, want nil — a failed bootstrap must not be "+
			"remembered as the permanent answer", err)
	}
	if c == nil || c.Endpoint != "config:443" {
		t.Fatalf("third attempt: client = %v, want a dialled client", c)
	}
	if got := d.calls.Load(); got != 3 {
		t.Fatalf("dialled %d times, want 3", got)
	}
}

func TestSuccessfulBootstrapIsShared(t *testing.T) {
	d := &dialer{}
	var b Bootstrapper

	first, err := b.Get(d.dial)
	if err != nil {
		t.Fatalf("Get() err = %v, want nil", err)
	}
	second, err := b.Get(d.dial)
	if err != nil {
		t.Fatalf("second Get() err = %v, want nil", err)
	}
	if first != second {
		t.Fatal("Get returned two different clients")
	}
	if got := d.calls.Load(); got != 1 {
		t.Fatalf("dialled %d times, want 1", got)
	}
}

// TestHerdAfterAnOutageDialsOnce is the discriminator at scale: the first wave
// of callers hits an unreachable service, and the wave after it must recover —
// with exactly one successful dial shared by everyone.
func TestHerdAfterAnOutageDialsOnce(t *testing.T) {
	const callers = 128

	base := runtime.NumGoroutine()

	d := &dialer{failures: callers}
	var b Bootstrapper

	// First wave: the service is down for every one of them.
	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := b.Get(d.dial); err == nil {
				t.Error("Get() succeeded while the service was unreachable")
			}
		}()
	}
	wg.Wait()

	// Second wave: the service is up.
	got := make([]*Client, callers)
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, err := b.Get(d.dial)
			if err != nil {
				t.Errorf("Get() err = %v, want nil once the service is up", err)
				return
			}
			got[i] = c
		}()
	}
	wg.Wait()

	for i, c := range got {
		if c == nil {
			t.Fatalf("caller %d never got a client — the bootstrap cached its failure", i)
		}
		if c != got[0] {
			t.Fatalf("caller %d got a different client — the successful bootstrap must "+
				"be shared", i)
		}
	}
	if want := int64(callers + 1); d.calls.Load() != want {
		t.Fatalf("dialled %d times, want %d — one dial per failing caller, then exactly "+
			"one successful dial", d.calls.Load(), want)
	}

	settle(t, "the callers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
