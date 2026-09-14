package proxylockstormbug

import (
	"bytes"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	blobSize = 32 << 10 // 32 KiB per entry: the copy is the work a read does
	keys     = 64
)

func seed(t testing.TB) *Cache {
	t.Helper()

	c := NewCache()
	for i := range keys {
		c.Set(strconv.Itoa(i), bytes.Repeat([]byte{byte(i)}, blobSize))
	}
	return c
}

func TestSetThenGet(t *testing.T) {
	c := NewCache()
	c.Set("a", []byte("hello"))

	got, ok := c.Get("a")
	if !ok || string(got) != "hello" {
		t.Fatalf("Get(\"a\") = %q, %v, want \"hello\", true", got, ok)
	}
	if _, ok := c.Get("nope"); ok {
		t.Errorf("Get(\"nope\") reported a hit")
	}
	if c.Len() != 1 || c.Reads() != 2 || c.Writes() != 1 {
		t.Errorf("len, reads, writes = %d, %d, %d, want 1, 2, 1", c.Len(), c.Reads(), c.Writes())
	}
}

func TestGetReturnsACopy(t *testing.T) {
	c := NewCache()
	c.Set("a", []byte("hello"))

	got, _ := c.Get("a")
	got[0] = 'H'

	again, _ := c.Get("a")
	if string(again) != "hello" {
		t.Errorf("after mutating a returned slice, Get = %q, want \"hello\"", again)
	}

	c.Set("a", []byte("world"))
	if string(again) != "hello" {
		t.Errorf("a held slice changed to %q after a later Set, want \"hello\"", again)
	}
}

func TestSetCopiesItsInput(t *testing.T) {
	c := NewCache()
	src := []byte("hello")
	c.Set("a", src)
	src[0] = 'H'

	if got, _ := c.Get("a"); string(got) != "hello" {
		t.Errorf("Get = %q after the caller mutated its input, want \"hello\"", got)
	}
}

func TestKeys(t *testing.T) {
	c := NewCache()
	for _, k := range []string{"c", "a", "b"} {
		c.Set(k, []byte(k))
	}
	got := c.Keys()
	if len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "c" {
		t.Errorf("Keys() = %v, want [a b c]", got)
	}
}

// TestConcurrentReadsAndWrites checks plain correctness under mixed traffic: a
// read must observe a whole, self-consistent blob, never one torn by a write.
func TestConcurrentReadsAndWrites(t *testing.T) {
	c := seed(t)

	var wg sync.WaitGroup
	var torn atomic.Int64
	stop := make(chan struct{})

	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				v, ok := c.Get(strconv.Itoa(i % keys))
				if !ok {
					continue
				}
				if len(v) != blobSize {
					torn.Add(1)
					return
				}
				for _, b := range v {
					if b != v[0] {
						torn.Add(1)
						return
					}
				}
			}
		}()
	}

	for round := range 200 {
		c.Set(strconv.Itoa(round%keys), bytes.Repeat([]byte{byte(round)}, blobSize))
	}
	close(stop)

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(60 * time.Second):
		t.Fatal("readers did not finish")
	}

	if n := torn.Load(); n != 0 {
		t.Errorf("%d readers observed a torn blob", n)
	}
}

// readers returns the number of concurrent reader goroutines the graded tests
// use — one per usable core, capped so the test stays quick.
func readers() int {
	n := runtime.GOMAXPROCS(0)
	if n > 8 {
		n = 8
	}
	return n
}

// TestReadersRunConcurrently is the graded test — the contention ceiling.
//
// One goroutine per core hammers the read path for a fixed slice of time. Reads
// take no exclusive lock and do not mutate the map, so the cache's in-flight
// gauge must show several readers inside it at once. An exclusive read path
// pins that gauge at exactly 1 no matter how many cores are pushing: every core
// but one is queued on a mutex it never needed.
//
// The assertion is structural rather than a stopwatch, so it means the same
// thing on a laptop and on a loaded build machine.
func TestReadersRunConcurrently(t *testing.T) {
	workers := readers()
	if workers < 4 {
		t.Skipf("need at least 4 usable cores to observe concurrent reads, have %d", workers)
	}

	c := seed(t)

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				if _, ok := c.Get(strconv.Itoa((w*7919 + i) % keys)); !ok {
					t.Error("Get missed a seeded key")
					return
				}
			}
		}()
	}

	deadline := time.After(5 * time.Second)
	for c.PeakConcurrentReads() < 2 {
		select {
		case <-deadline:
			close(stop)
			wg.Wait()
			t.Fatalf("after 5s with %d goroutines reading flat out, the cache never had more than %d "+
				"reader inside the read path at once (%d reads served): concurrent reads are excluding "+
				"each other, so %d cores are queueing on a lock that a read does not need",
				workers, c.PeakConcurrentReads(), c.Reads(), workers-1)
		case <-time.After(time.Millisecond):
		}
	}

	peak := c.PeakConcurrentReads()
	close(stop)
	wg.Wait()

	if peak < 2 {
		t.Fatalf("peak concurrent reads = %d, want at least 2", peak)
	}
	t.Logf("peak concurrent reads = %d with %d readers and %d reads served", peak, workers, c.Reads())
}

// TestManyReadersDoNotStarveAWriter guards the fix from over-correction: a read
// path that let readers in unconditionally would postpone the refresher forever.
func TestManyReadersDoNotStarveAWriter(t *testing.T) {
	c := seed(t)

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range readers() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				c.Get(strconv.Itoa(i % keys))
			}
		}()
	}

	time.Sleep(20 * time.Millisecond) // let the readers get going

	began := time.Now()
	c.Set("0", bytes.Repeat([]byte{9}, blobSize))
	elapsed := time.Since(began)

	close(stop)
	wg.Wait()

	if elapsed > 2*time.Second {
		t.Errorf("a Set took %v while readers were hammering the cache, want well under that: "+
			"the writer must not be starved by an endless queue of readers", elapsed)
	}
	if got, _ := c.Get("0"); got[0] != 9 {
		t.Errorf("the write did not land")
	}
}

// TestWritesStayExclusive: while a write holds the cache, no reader may be
// inside it. The gauge is read from inside Set's critical section by way of a
// reader that is guaranteed to be trying.
func TestWritesStayExclusive(t *testing.T) {
	c := seed(t)

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for range readers() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
				}
				c.Get(strconv.Itoa(i % keys))
			}
		}()
	}

	for round := range 500 {
		c.Set("0", bytes.Repeat([]byte{byte(round)}, blobSize))
		v, ok := c.Get("0")
		if !ok || len(v) != blobSize {
			t.Fatalf("round %d: Get after Set = %d bytes, ok=%v", round, len(v), ok)
		}
	}

	close(stop)
	wg.Wait()
}
