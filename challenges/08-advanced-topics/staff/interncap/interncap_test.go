package interncap

import (
	"strconv"
	"testing"
	"time"
	"unsafe"
)

func TestInternReturnsTheName(t *testing.T) {
	in := New(4)
	if got := in.Intern([]byte("alpha")); got != "alpha" {
		t.Errorf("Intern = %q, want alpha", got)
	}
}

func TestInternSharesRepeatedNames(t *testing.T) {
	in := New(4)
	a := in.Intern([]byte("alpha"))
	b := in.Intern([]byte("alpha"))
	if unsafe.StringData(a) != unsafe.StringData(b) {
		t.Error("two interns of one name did not share storage")
	}
	if in.Len() != 1 {
		t.Errorf("Len = %d, want 1", in.Len())
	}
}

func TestInternStopsStoringAtMax(t *testing.T) {
	in := New(2)
	in.Intern([]byte("a"))
	in.Intern([]byte("b"))
	if got := in.Intern([]byte("c")); got != "c" {
		t.Errorf("Intern past max = %q, want c", got)
	}
	if in.Len() != 2 {
		t.Errorf("Len = %d, want 2 — a full interner must not grow", in.Len())
	}
}

func TestInternKeepsServingHeldNamesWhenFull(t *testing.T) {
	in := New(1)
	first := in.Intern([]byte("a"))
	in.Intern([]byte("b"))
	again := in.Intern([]byte("a"))
	if unsafe.StringData(first) != unsafe.StringData(again) {
		t.Error("a held name stopped being shared once the interner filled")
	}
}

func TestInternResultDoesNotAliasInput(t *testing.T) {
	in := New(4)
	buf := []byte("name")
	got := in.Intern(buf)
	copy(buf, "ZZZZ")
	if got != "name" {
		t.Errorf("Intern result changed with the input: %q", got)
	}
}

// TestInternBoundedUnderDistinctStream is the dial: a stream of distinct
// names must not grow the interner past max.
func TestInternBoundedUnderDistinctStream(t *testing.T) {
	const max = 1024
	in := New(max)
	done := make(chan int, 1)
	go func() {
		buf := make([]byte, 0, 16)
		for i := 0; i < 500000; i++ {
			buf = strconv.AppendInt(buf[:0], int64(i), 10)
			in.Intern(buf)
		}
		done <- in.Len()
	}()
	select {
	case n := <-done:
		if n > max {
			t.Errorf("Len = %d after 500000 distinct names, want at most %d", n, max)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("500000 interns did not finish in 3s")
	}
}

func TestInternHitAllocatesNothing(t *testing.T) {
	in := New(4)
	in.Intern([]byte("alpha"))
	probe := []byte("alpha")
	if got := testing.AllocsPerRun(100, func() { in.Intern(probe) }); got != 0 {
		t.Errorf("AllocsPerRun = %v, want 0 on a hit", got)
	}
}
