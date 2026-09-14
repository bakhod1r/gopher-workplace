package readerpressure

import (
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLookup(t *testing.T) {
	cases := []struct {
		name   string
		routes map[string]string
		host   string
		want   string
		wantOK bool
	}{
		{"known_host", map[string]string{"a.example": "be1"}, "a.example", "be1", true},
		{"unknown_host", map[string]string{"a.example": "be1"}, "b.example", "", false},
		{"empty_table", nil, "a.example", "", false},
		{"several_routes", map[string]string{"a": "1", "b": "2"}, "b", "2", true},
		{"empty_host", map[string]string{"": "root"}, "", "root", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tbl := NewTable(tc.routes)
			got, ok := tbl.Lookup(tc.host)
			if got != tc.want || ok != tc.wantOK {
				t.Errorf("Lookup(%q) = (%q, %v), want (%q, %v)", tc.host, got, ok, tc.want, tc.wantOK)
			}
		})
	}
}

func TestInstallReplacesTheTable(t *testing.T) {
	tbl := NewTable(map[string]string{"a": "old"})
	tbl.Install(map[string]string{"a": "new", "b": "extra"})

	if got, _ := tbl.Lookup("a"); got != "new" {
		t.Errorf("Lookup(a) = %q, want new", got)
	}
	if _, ok := tbl.Lookup("b"); !ok {
		t.Error("Lookup(b) not found after Install")
	}
}

func TestCallerCannotMutateTheInstalledTable(t *testing.T) {
	routes := map[string]string{"a": "be1"}
	tbl := NewTable(routes)
	routes["a"] = "hijacked"

	if got, _ := tbl.Lookup("a"); got != "be1" {
		t.Errorf("Lookup(a) = %q, want be1 — the table shares the caller's map", got)
	}
}

// TestLookupsRunConcurrently is the read-mostly requirement: with far more
// readers than writers, lookups must overlap. Two goroutines are held inside
// Lookup at once; an exclusive lock admits only one and the second never
// arrives.
func TestLookupsRunConcurrently(t *testing.T) {
	const readers = 2

	tbl := NewTable(map[string]string{"a": "be1"})

	arrived := make(chan struct{}, readers)
	release := make(chan struct{})
	tbl.inLookup = func() {
		arrived <- struct{}{}
		<-release
	}

	done := make(chan struct{}, readers)
	for i := 0; i < readers; i++ {
		go func() {
			tbl.Lookup("a")
			done <- struct{}{}
		}()
	}

	for i := 0; i < readers; i++ {
		select {
		case <-arrived:
		case <-time.After(3 * time.Second):
			t.Fatalf("only %d of %d readers were admitted at once: lookups exclude each other", i, readers)
		}
	}
	close(release)

	for i := 0; i < readers; i++ {
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("a lookup never returned")
		}
	}
}

// TestReadMostlyLoad is the pressure test: 100_000 lookups spread across the
// cores against a writer that keeps reinstalling the table, with every answer
// correct and the run race-free.
func TestReadMostlyLoad(t *testing.T) {
	const lookups = 100_000

	readers := runtime.GOMAXPROCS(0)
	if readers < 2 {
		readers = 2
	}
	perReader := lookups / readers

	routes := map[string]string{}
	for i := 0; i < 16; i++ {
		routes["host-"+strconv.Itoa(i)] = "be-" + strconv.Itoa(i)
	}
	tbl := NewTable(routes)

	var bad int64
	start := make(chan struct{})
	stop := make(chan struct{})

	var readersWG, writerWG sync.WaitGroup

	readersWG.Add(readers)
	for r := 0; r < readers; r++ {
		go func() {
			defer readersWG.Done()
			<-start
			for i := 0; i < perReader; i++ {
				host := "host-" + strconv.Itoa(i%16)
				got, ok := tbl.Lookup(host)
				if !ok || got != "be-"+strconv.Itoa(i%16) {
					atomic.AddInt64(&bad, 1)
				}
			}
		}()
	}

	writerWG.Add(1)
	go func() {
		defer writerWG.Done()
		<-start
		for {
			select {
			case <-stop:
				return
			default:
			}
			tbl.Install(routes)
		}
	}()

	close(start)

	finished := make(chan struct{})
	go func() {
		readersWG.Wait()
		close(finished)
	}()

	select {
	case <-finished:
	case <-time.After(20 * time.Second):
		t.Fatal("the lookups never drained under a concurrent writer")
	}

	close(stop)
	writerWG.Wait()

	if bad != 0 {
		t.Fatalf("%d lookups returned the wrong backend", bad)
	}
}
