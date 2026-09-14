package singletononcecopybug

import (
	"sync"
	"testing"
)

func TestLookupReturnsTheRegisteredPool(t *testing.T) {
	ResetOpens()
	p := Register("a")
	if got := Lookup("a"); got != p {
		t.Error("Lookup returned a different pool than Register")
	}
}

func TestLookupUnknown(t *testing.T) {
	if got := Lookup("nosuchpool"); got != nil {
		t.Errorf("Lookup = %v, want nil", got)
	}
}

func TestConnIsOpenedOncePerPool(t *testing.T) {
	ResetOpens()
	Register("b")

	first := Lookup("b").Conn()
	second := Lookup("b").Conn()

	if first != second {
		t.Errorf("connections differ: %v vs %v", first, second)
	}
	if got := Opens(); got != 1 {
		t.Errorf("Opens = %d, want 1", got)
	}
}

func TestSeparatePoolsOpenSeparateConnections(t *testing.T) {
	ResetOpens()
	Register("c")
	Register("d")

	_ = Lookup("c").Conn()
	_ = Lookup("d").Conn()

	if got := Opens(); got != 2 {
		t.Errorf("Opens = %d, want 2", got)
	}
}

func TestManyLookupsShareOneConnection(t *testing.T) {
	ResetOpens()
	Register("e")

	for range 10 {
		_ = Lookup("e").Conn()
	}
	if got := Opens(); got != 1 {
		t.Errorf("Opens = %d, want 1: each lookup must reach the same pool", got)
	}
}

func TestPoolNameSurvivesLookup(t *testing.T) {
	Register("f")
	if got := Lookup("f").Name(); got != "f" {
		t.Errorf("Name = %q, want \"f\"", got)
	}
}

// TestConcurrentLookupOpensOnce is the graded test: many goroutines resolving the
// same name must share one connection. Run under -race (make test does).
func TestConcurrentLookupOpensOnce(t *testing.T) {
	ResetOpens()
	Register("g")

	const workers = 32
	var wg sync.WaitGroup
	start := make(chan struct{})
	conns := make([]*Conn, workers)

	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			conns[i] = Lookup("g").Conn()
		}()
	}

	close(start)
	wg.Wait()

	for i, c := range conns {
		if c != conns[0] {
			t.Fatalf("goroutine %d got connection %d, goroutine 0 got %d", i, c.ID, conns[0].ID)
		}
	}
	if got := Opens(); got != 1 {
		t.Errorf("Opens = %d, want 1", got)
	}
}
