package genericcache

import (
	"sync"
	"testing"
)

type Buf struct {
	N    int
	Name string
}

func TestGetZeroed(t *testing.T) {
	p := NewPool[Buf]()
	b := p.Get()
	if b.N != 0 || b.Name != "" {
		t.Fatalf("fresh Get = %+v, want zero", *b)
	}
	b.N, b.Name = 7, "dirty"
	p.Put(b)
	again := p.Get()
	if again.N != 0 || again.Name != "" {
		t.Errorf("recycled Get = %+v, want zero: Get must reset", *again)
	}
}

func TestGetNeverNil(t *testing.T) {
	p := NewPool[Buf]()
	for i := 0; i < 10; i++ {
		if p.Get() == nil {
			t.Fatal("Get returned nil")
		}
	}
}

func TestPutNilIsSafe(t *testing.T) {
	p := NewPool[Buf]()
	p.Put(nil)
	if p.Get() == nil {
		t.Fatal("Get returned nil after Put(nil)")
	}
}

func TestPoolReuses(t *testing.T) {
	p := NewPool[Buf]()
	b := p.Get()
	p.Put(b)
	n := testing.AllocsPerRun(500, func() {
		v := p.Get()
		p.Put(v)
	})
	if n > 1 {
		t.Errorf("allocs = %v, want at most 1: the pool must recycle", n)
	}
}

func TestPoolConcurrent(t *testing.T) {
	p := NewPool[Buf]()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 300; j++ {
				v := p.Get()
				if v.N != 0 {
					t.Error("borrowed a dirty value")
					return
				}
				v.N = j
				p.Put(v)
			}
		}()
	}
	wg.Wait()
}
