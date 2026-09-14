package failfasthalfopenbug

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var errUpstream = errors.New("upstream down")

type clock struct {
	mu sync.Mutex
	t  time.Time
}

func newClock() *clock { return &clock{t: time.Unix(0, 0)} }

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func failing() error { return errUpstream }
func ok() error      { return nil }

// tripped returns a breaker that is open, plus its clock.
func tripped(t *testing.T, threshold int, cooldown time.Duration) (*Breaker, *clock) {
	t.Helper()

	b := New(threshold, cooldown)
	c := newClock()
	b.SetClock(c.now)
	for range threshold {
		b.Call(failing)
	}
	if b.State() != Open {
		t.Fatalf("State = %v, want open", b.State())
	}
	return b, c
}

func TestClosedAdmits(t *testing.T) {
	b := New(3, time.Minute)

	if err := b.Call(ok); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if b.UpstreamCalls() != 1 {
		t.Errorf("UpstreamCalls = %d, want 1", b.UpstreamCalls())
	}
}

func TestOpenRefuses(t *testing.T) {
	b, _ := tripped(t, 3, time.Minute)
	before := b.UpstreamCalls()

	if err := b.Call(ok); !errors.Is(err, ErrOpen) {
		t.Errorf("err = %v, want ErrOpen", err)
	}
	if b.UpstreamCalls() != before {
		t.Error("an open breaker called the upstream")
	}
}

func TestCooldownMovesToHalfOpen(t *testing.T) {
	b, c := tripped(t, 2, time.Minute)

	c.advance(time.Minute)

	if b.State() != HalfOpen {
		t.Errorf("State = %v, want half-open", b.State())
	}
}

func TestSuccessfulProbeCloses(t *testing.T) {
	b, c := tripped(t, 2, time.Minute)
	c.advance(time.Minute)

	if err := b.Call(ok); err != nil {
		t.Fatalf("probe err = %v, want nil", err)
	}
	if b.State() != Closed {
		t.Errorf("State = %v, want closed", b.State())
	}
	if b.Probing() {
		t.Error("Probing = true after the probe returned")
	}
}

func TestFailedProbeReopens(t *testing.T) {
	b, c := tripped(t, 2, time.Minute)
	c.advance(time.Minute)

	if err := b.Call(failing); !errors.Is(err, errUpstream) {
		t.Fatalf("probe err = %v, want the upstream error", err)
	}
	if b.State() != Open {
		t.Errorf("State = %v, want open", b.State())
	}
	if b.Probing() {
		t.Error("Probing = true after the probe returned")
	}
}

func TestFailedProbeRestartsTheCooldown(t *testing.T) {
	b, c := tripped(t, 2, time.Minute)
	c.advance(time.Minute)
	b.Call(failing) // the probe fails

	before := b.UpstreamCalls()
	for range 100 {
		b.Call(failing)
	}
	if b.UpstreamCalls() != before {
		t.Errorf("the upstream was called again before the new cooldown elapsed")
	}

	c.advance(time.Minute)
	if b.State() != HalfOpen {
		t.Errorf("State = %v, want half-open after another cooldown", b.State())
	}
}

func TestSecondCallerIsRefusedWhileAProbeIsInFlight(t *testing.T) {
	b, c := tripped(t, 2, time.Minute)
	c.advance(time.Minute)

	entered := make(chan struct{})
	release := make(chan struct{})
	probeDone := make(chan struct{})

	go func() {
		defer close(probeDone)
		b.Call(func() error {
			close(entered)
			<-release
			return nil
		})
	}()

	<-entered // the probe is inside the upstream call

	if !b.Probing() {
		t.Error("Probing = false while a probe is in flight")
	}
	if err := b.Call(ok); !errors.Is(err, ErrOpen) {
		t.Errorf("err = %v, want ErrOpen: only one probe may be in flight", err)
	}

	close(release)
	<-probeDone

	if b.State() != Closed {
		t.Errorf("State = %v, want closed after the successful probe", b.State())
	}
}

// The difficulty dial: the whole backlog arrives the instant the cooldown
// expires. Exactly one of them may reach a recovering upstream.
func TestOnlyOneProbeReachesTheUpstream(t *testing.T) {
	const callers = 1000

	b, c := tripped(t, 3, time.Minute)
	before := b.UpstreamCalls()
	c.advance(time.Minute)

	var attempts atomic.Int64
	start := make(chan struct{})

	var wg sync.WaitGroup
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			b.Call(func() error {
				attempts.Add(1)
				time.Sleep(time.Millisecond) // the probe is not instant
				return errUpstream
			})
		}()
	}
	close(start)
	wg.Wait()

	if got := attempts.Load(); got != 1 {
		t.Errorf("%d of %d callers reached the upstream, want 1: half-open admits one probe",
			got, callers)
	}
	if got := b.UpstreamCalls() - before; got != 1 {
		t.Errorf("UpstreamCalls grew by %d, want 1", got)
	}
}

func TestProbeSlotIsReleasedForTheNextWindow(t *testing.T) {
	const windows = 5

	b, c := tripped(t, 3, time.Minute)
	before := b.UpstreamCalls()

	var attempts atomic.Int64
	for range windows {
		c.advance(time.Minute)
		var wg sync.WaitGroup
		for range 50 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				b.Call(func() error {
					attempts.Add(1)
					time.Sleep(time.Millisecond)
					return errUpstream
				})
			}()
		}
		wg.Wait()
	}

	if got := attempts.Load(); got != windows {
		t.Errorf("the upstream was called %d times over %d windows, want %d", got, windows, windows)
	}
	if got := b.UpstreamCalls() - before; got != windows {
		t.Errorf("UpstreamCalls grew by %d, want %d", got, windows)
	}
}

func TestRecoveryResumesNormalTraffic(t *testing.T) {
	b, c := tripped(t, 3, time.Minute)
	c.advance(time.Minute)

	if err := b.Call(ok); err != nil {
		t.Fatalf("probe err = %v", err)
	}

	before := b.UpstreamCalls()
	for range 10 {
		if err := b.Call(ok); err != nil {
			t.Fatalf("err = %v, want nil once closed", err)
		}
	}
	if got := b.UpstreamCalls() - before; got != 10 {
		t.Errorf("UpstreamCalls grew by %d, want 10: a closed breaker admits everything", got)
	}
}
