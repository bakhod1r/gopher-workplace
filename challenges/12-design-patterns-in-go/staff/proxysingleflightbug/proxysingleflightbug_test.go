package proxysingleflightbug

import (
	"errors"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var errDown = errors.New("origin unreachable")

// waitFor runs fn in a goroutine and fails the test if it has not finished
// within d, so a lost wakeup cannot hang the test binary.
func waitFor(t *testing.T, d time.Duration, what string, fn func()) {
	t.Helper()

	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()

	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s did not finish within %v", what, d)
	}
}

// slowOrigin is a subject that answers one caller at a time, taking per call to
// do it — a rate-limited origin. It records how many calls it saw and the
// highest number of callers that were ever inside it at once.
type slowOrigin struct {
	per time.Duration

	gate    sync.Mutex
	calls   atomic.Int64
	inside  atomic.Int64
	maxSeen atomic.Int64
}

func (o *slowOrigin) Load(key string) (string, error) {
	o.calls.Add(1)
	if n := o.inside.Add(1); n > o.maxSeen.Load() {
		o.maxSeen.Store(n)
	}
	o.gate.Lock()
	time.Sleep(o.per)
	o.gate.Unlock()
	o.inside.Add(-1)
	return "v:" + key, nil
}

func TestMissThenHit(t *testing.T) {
	calls := 0
	c := NewCache(LoaderFunc(func(k string) (string, error) {
		calls++
		return "v:" + k, nil
	}))

	if got, err := c.Load("a"); got != "v:a" || err != nil {
		t.Fatalf("Load = %q, %v, want \"v:a\", nil", got, err)
	}
	if got, _ := c.Load("a"); got != "v:a" {
		t.Fatalf("second Load = %q, want the cached \"v:a\"", got)
	}
	if calls != 1 {
		t.Errorf("origin calls = %d, want 1", calls)
	}
	if c.Hits() != 1 || c.Misses() != 1 || c.Joined() != 0 {
		t.Errorf("hits, misses, joined = %d, %d, %d, want 1, 1, 0", c.Hits(), c.Misses(), c.Joined())
	}
}

func TestErrorsAreNotCached(t *testing.T) {
	var calls atomic.Int64
	c := NewCache(LoaderFunc(func(k string) (string, error) {
		calls.Add(1)
		return "", errDown
	}))

	for range 3 {
		if _, err := c.Load("x"); !errors.Is(err, errDown) {
			t.Fatalf("Load = %v, want errDown", err)
		}
	}
	if calls.Load() != 3 {
		t.Errorf("origin calls = %d, want 3", calls.Load())
	}
	if c.Len() != 0 {
		t.Errorf("Len() = %d, want 0", c.Len())
	}
}

// TestJoinersShareTheFailure: a stampede on a failing key still costs one call,
// and every caller gets the error rather than a fabricated value.
func TestJoinersShareTheFailure(t *testing.T) {
	const callers = 64

	var calls atomic.Int64
	release := make(chan struct{})
	c := NewCache(LoaderFunc(func(k string) (string, error) {
		calls.Add(1)
		<-release
		return "", errDown
	}))

	var wg sync.WaitGroup
	bad := make(chan string, callers)
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := c.Load("x")
			if !errors.Is(err, errDown) || v != "" {
				bad <- strconv.Quote(v)
			}
		}()
	}

	time.Sleep(50 * time.Millisecond) // let every caller arrive at the cache
	close(release)

	waitFor(t, 5*time.Second, "the stampede", wg.Wait)
	close(bad)

	if n := len(bad); n != 0 {
		t.Errorf("%d of %d callers did not receive errDown", n, callers)
	}
	if got := calls.Load(); got != 1 {
		t.Errorf("origin calls = %d, want 1: a failing load is shared by its joiners too", got)
	}
	if c.Len() != 0 {
		t.Errorf("Len() = %d, want 0: a failed load is never cached", c.Len())
	}
}

func TestAReloadIsSingleFlightedAgain(t *testing.T) {
	var calls atomic.Int64
	o := &slowOrigin{per: 20 * time.Millisecond}
	c := NewCache(LoaderFunc(func(k string) (string, error) {
		calls.Add(1)
		return o.Load(k)
	}))

	c.Load("a")
	c.Invalidate("a")

	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Load("a")
		}()
	}
	waitFor(t, 5*time.Second, "the second stampede", wg.Wait)

	if got := calls.Load(); got != 2 {
		t.Errorf("origin calls = %d, want 2: the reload must be collapsed just like the first load", got)
	}
}

// TestStampedeOnOneKey is the graded test. 200 goroutines want the same cold key
// at the same instant. The origin serves one caller at a time and takes 5ms to do
// it, so every duplicate call is 5ms added to the wall clock of the whole
// stampede: collapsing them is not a nicety, it is the difference between one
// round trip and two hundred.
func TestStampedeOnOneKey(t *testing.T) {
	const callers = 200
	const per = 5 * time.Millisecond
	const ceiling = 400 * time.Millisecond

	o := &slowOrigin{per: per}
	c := NewCache(o)

	start := make(chan struct{})
	var wg sync.WaitGroup
	var wrong atomic.Int64

	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			v, err := c.Load("cold")
			if err != nil || v != "v:cold" {
				wrong.Add(1)
			}
		}()
	}

	began := time.Now()
	close(start)
	waitFor(t, 30*time.Second, "the stampede", wg.Wait)
	elapsed := time.Since(began)

	if n := wrong.Load(); n != 0 {
		t.Fatalf("%d of %d callers got the wrong result", n, callers)
	}
	if got := o.calls.Load(); got != 1 {
		t.Errorf("the origin was called %d times for one cold key, want 1: "+
			"%d goroutines that arrived while the load was in flight started a load of their own "+
			"instead of joining the one already running", got, got-1)
	}
	if got := o.maxSeen.Load(); got != 1 {
		t.Errorf("peak concurrent callers inside the origin = %d, want 1", got)
	}
	if elapsed > ceiling {
		t.Errorf("the stampede took %v, want under %v: at %v per serialised origin call, "+
			"%d duplicate loads cost %v of pure waiting",
			elapsed.Round(time.Millisecond), ceiling, per, o.calls.Load()-1,
			(time.Duration(o.calls.Load()-1) * per).Round(time.Millisecond))
	}
	if c.Joined() != callers-1 {
		t.Errorf("joined = %d, want %d: every caller but the leader should have attached to the in-flight load",
			c.Joined(), callers-1)
	}
	if c.Misses() != 1 {
		t.Errorf("misses = %d, want 1", c.Misses())
	}
}

// TestStampedeAcrossManyKeys is the second half of the dial: 400 distinct cold
// keys, 16 goroutines racing for each. The origin must see exactly 400 calls, and
// a slow load of one key must never block another.
func TestStampedeAcrossManyKeys(t *testing.T) {
	const keys = 400
	const perKey = 16

	o := &slowOrigin{per: 200 * time.Microsecond}
	c := NewCache(o)

	start := make(chan struct{})
	var wg sync.WaitGroup
	var wrong atomic.Int64

	for i := range keys {
		key := strconv.Itoa(i)
		for range perKey {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				if v, err := c.Load(key); err != nil || v != "v:"+key {
					wrong.Add(1)
				}
			}()
		}
	}

	close(start)
	waitFor(t, 30*time.Second, "the multi-key stampede", wg.Wait)

	if n := wrong.Load(); n != 0 {
		t.Fatalf("%d callers got the wrong result", n)
	}
	if got := o.calls.Load(); got != keys {
		t.Errorf("origin calls = %d for %d cold keys, want %d: %d of the %d calls were duplicates",
			got, keys, keys, got-keys, got)
	}
	if c.Len() != keys {
		t.Errorf("Len() = %d, want %d", c.Len(), keys)
	}
	if c.Misses() != keys {
		t.Errorf("misses = %d, want %d", c.Misses(), keys)
	}
}

func TestHitsAndJoinsAreDistinct(t *testing.T) {
	c := NewCache(LoaderFunc(func(k string) (string, error) { return "v:" + k, nil }))

	c.Load("a")
	c.Load("a")
	c.Load("a")

	if c.Misses() != 1 || c.Hits() != 2 {
		t.Errorf("misses, hits = %d, %d, want 1, 2", c.Misses(), c.Hits())
	}
	if c.Joined() != 0 {
		t.Errorf("joined = %d, want 0: a cached read is a hit, not a join", c.Joined())
	}
}
