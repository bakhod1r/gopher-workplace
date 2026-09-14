package cowconfig

import (
	"strconv"
	"sync"
	"testing"
)

func TestGetBeforeSet(t *testing.T) {
	if v, ok := Get("nothing"); ok || v != "" {
		t.Errorf("Get before Set = %q, %v, want \"\", false", v, ok)
	}
}

func TestSetGet(t *testing.T) {
	Set(map[string]string{"a": "1"})
	if v, ok := Get("a"); !ok || v != "1" {
		t.Errorf("Get(a) = %q, %v, want 1, true", v, ok)
	}
	if _, ok := Get("b"); ok {
		t.Error("Get(b) reported ok, want false")
	}
	Set(map[string]string{"b": "2"})
	if _, ok := Get("a"); ok {
		t.Error("the old snapshot is still visible after Set")
	}
	if v, _ := Get("b"); v != "2" {
		t.Errorf("Get(b) = %q, want 2", v)
	}
}

func TestSetCopies(t *testing.T) {
	m := map[string]string{"a": "1"}
	Set(m)
	m["a"] = "mutated"
	if v, _ := Get("a"); v != "1" {
		t.Errorf("Get(a) = %q, want 1: Set must snapshot the caller's map", v)
	}
}

func TestConcurrentReadersAndWriters(t *testing.T) {
	Set(map[string]string{"k": "0"})
	var wg sync.WaitGroup
	stop := make(chan struct{})
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if _, ok := Get("k"); !ok {
					t.Error("key k vanished during a swap")
					return
				}
			}
		}()
	}
	for i := 0; i < 500; i++ {
		Set(map[string]string{"k": strconv.Itoa(i)})
	}
	close(stop)
	wg.Wait()
}

func TestGetNoAlloc(t *testing.T) {
	Set(map[string]string{"a": "1"})
	if n := testing.AllocsPerRun(500, func() { Get("a") }); n != 0 {
		t.Errorf("allocs = %v, want 0: a read is a load plus a lookup", n)
	}
}
