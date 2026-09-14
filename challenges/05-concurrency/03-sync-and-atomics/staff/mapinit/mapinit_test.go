package mapinit

import (
	"fmt"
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

// builder counts handshakes and makes each one slow enough that concurrent
// callers overlap inside it.
type builder struct {
	calls atomic.Int64
}

func (b *builder) for_(region string) func() *Conn {
	return func() *Conn {
		b.calls.Add(1)
		runtime.Gosched()
		return &Conn{Region: region}
	}
}

func TestGetIsStableForOneCaller(t *testing.T) {
	var r Registry
	var b builder

	first := r.Get("eu", b.for_("eu"))
	second := r.Get("eu", b.for_("eu"))
	other := r.Get("us", b.for_("us"))

	if first != second {
		t.Fatal("Get returned two different connections for the same region")
	}
	if first == other {
		t.Fatal("Get returned the same connection for two regions")
	}
	if got := b.calls.Load(); got != 2 {
		t.Fatalf("built %d connections, want 2 (one per region)", got)
	}
	if first.Region != "eu" || other.Region != "us" {
		t.Fatalf("regions mixed up: %q and %q", first.Region, other.Region)
	}
}

// TestConcurrentFirstUseBuildsOnce is the discriminator: a cold registry hit by
// a thundering herd. Every caller must get the same connection, and only one
// handshake may be performed.
func TestConcurrentFirstUseBuildsOnce(t *testing.T) {
	const callers = 256

	base := runtime.NumGoroutine()

	var r Registry
	var b builder

	got := make([]*Conn, callers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			got[i] = r.Get("eu", b.for_("eu"))
		}()
	}
	close(start)
	wg.Wait()

	for i, c := range got {
		if c != got[0] {
			t.Fatalf("caller %d received a different connection — the registry handed out "+
				"more than one connection for one region", i)
		}
	}
	if calls := b.calls.Load(); calls != 1 {
		t.Fatalf("performed %d handshakes for one region, want 1 — the extra connections "+
			"are open on the upstream with nobody holding them", calls)
	}

	settle(t, "the callers to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestManyRegionsUnderLoad applies the scale pressure across keys.
func TestManyRegionsUnderLoad(t *testing.T) {
	const regions, callersPer = 200, 32

	var r Registry
	var b builder

	got := make([]*Conn, regions*callersPer)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for region := 0; region < regions; region++ {
		name := fmt.Sprintf("r%d", region)
		for c := 0; c < callersPer; c++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				got[region*callersPer+c] = r.Get(name, b.for_(name))
			}()
		}
	}
	close(start)
	wg.Wait()

	for region := 0; region < regions; region++ {
		first := got[region*callersPer]
		for c := 1; c < callersPer; c++ {
			if got[region*callersPer+c] != first {
				t.Fatalf("region %d handed out more than one connection", region)
			}
		}
	}
	if calls := b.calls.Load(); calls != regions {
		t.Fatalf("performed %d handshakes for %d regions, want %d", calls, regions, regions)
	}
}
