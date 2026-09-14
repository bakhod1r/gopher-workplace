package publishbarrier

import (
	"runtime"
	"strconv"
	"sync"
	"testing"
)

func snapshot(gen int64) *Snapshot {
	return &Snapshot{
		Generation: gen,
		Flags:      map[string]bool{"gen-" + strconv.FormatInt(gen, 10): true},
	}
}

func TestCurrent(t *testing.T) {
	cases := []struct {
		name      string
		publish   []int64
		wantGen   int64
		wantFound bool
	}{
		{"before_first_publish", nil, 0, false},
		{"one_publication", []int64{1}, 1, true},
		{"newest_wins", []int64{1, 2, 3}, 3, true},
		{"republish_same_generation", []int64{7, 7}, 7, true},
		{"long_sequence", []int64{1, 2, 3, 4, 5}, 5, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var p Publisher
			for _, gen := range tc.publish {
				p.Publish(snapshot(gen))
			}

			got, found := p.Current()
			if found != tc.wantFound {
				t.Fatalf("Current() found = %v, want %v", found, tc.wantFound)
			}
			if !found {
				return
			}
			if got.Generation != tc.wantGen {
				t.Errorf("Generation = %d, want %d", got.Generation, tc.wantGen)
			}
		})
	}
}

// TestPublicationIsAtomic is the pressure test: one watcher republishes
// 100_000 times while every other core reads on the request path. A reader
// must never see a snapshot whose flags do not match its generation, and the
// race detector must find no unsynchronised access to the published state.
func TestPublicationIsAtomic(t *testing.T) {
	const publishes = 100_000

	readers := runtime.GOMAXPROCS(0)
	if readers < 2 {
		readers = 2
	}

	var p Publisher
	p.Publish(snapshot(0))

	start := make(chan struct{})
	stop := make(chan struct{})
	var wg sync.WaitGroup

	wg.Add(readers)
	for r := 0; r < readers; r++ {
		go func() {
			defer wg.Done()
			<-start
			for {
				select {
				case <-stop:
					return
				default:
				}
				s, ok := p.Current()
				if !ok {
					t.Error("Current() reported no snapshot after the first publication")
					return
				}
				if s == nil {
					t.Error("Current() returned a nil snapshot while reporting one exists")
					return
				}
				key := "gen-" + strconv.FormatInt(s.Generation, 10)
				if !s.Flags[key] {
					t.Errorf("snapshot generation %d does not carry its own flags: %v", s.Generation, s.Flags)
					return
				}
			}
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		for gen := int64(1); gen <= publishes; gen++ {
			p.Publish(snapshot(gen))
		}
		close(stop)
	}()

	close(start)
	wg.Wait()

	got, ok := p.Current()
	if !ok || got.Generation != publishes {
		t.Fatalf("final snapshot = %v (found %v), want generation %d", got, ok, publishes)
	}
}

func TestReadersSeeEveryPublicationEventually(t *testing.T) {
	var p Publisher
	done := make(chan int64, 1)

	go func() {
		for {
			if s, ok := p.Current(); ok && s.Generation == 42 {
				done <- s.Generation
				return
			}
			runtime.Gosched()
		}
	}()

	p.Publish(snapshot(42))

	if got := <-done; got != 42 {
		t.Errorf("reader saw generation %d, want 42", got)
	}
}
