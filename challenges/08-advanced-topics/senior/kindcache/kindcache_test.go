package kindcache

import (
	"sync"
	"testing"
)

type Point struct {
	X, Y int
	tag  string
}

type Other struct {
	Name string
}

func TestFields(t *testing.T) {
	got := Fields(Point{})
	if len(got) != 2 || got[0] != "X" || got[1] != "Y" {
		t.Errorf("Fields(Point{}) = %v, want [X Y]", got)
	}
	if got := Fields(Other{}); len(got) != 1 || got[0] != "Name" {
		t.Errorf("Fields(Other{}) = %v, want [Name]", got)
	}
}

func TestFieldsNonStruct(t *testing.T) {
	for _, v := range []any{nil, 1, "s", []int{1}, &Point{}} {
		if got := Fields(v); got != nil {
			t.Errorf("Fields(%T) = %v, want nil", v, got)
		}
	}
}

func TestFieldsCached(t *testing.T) {
	Fields(Point{}) // warm
	n := testing.AllocsPerRun(500, func() { Fields(Point{}) })
	if n != 0 {
		t.Errorf("allocs = %v, want 0: cache the per-type result", n)
	}
}

func TestFieldsConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 300; j++ {
				if len(Fields(Point{})) != 2 {
					t.Error("wrong field count under concurrency")
					return
				}
			}
		}()
	}
	wg.Wait()
}
