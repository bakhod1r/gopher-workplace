package poolbytes

import (
	"strconv"
	"sync"
	"testing"
)

func TestFormat(t *testing.T) {
	for _, n := range []int{0, 7, -7, 1234, -987654321} {
		if got, want := Format(n), strconv.Itoa(n); got != want {
			t.Errorf("Format(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestFormatRepeated(t *testing.T) {
	for i := 0; i < 50; i++ {
		if got, want := Format(i), strconv.Itoa(i); got != want {
			t.Fatalf("call %d: Format = %q, want %q", i, got, want)
		}
	}
}

func TestFormatOneAlloc(t *testing.T) {
	Format(1234) // warm the pool
	n := testing.AllocsPerRun(1000, func() { _ = Format(1234) })
	if n > 1 {
		t.Errorf("allocs = %v, want at most 1: only the result string may allocate", n)
	}
}

func TestFormatConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(base int) {
			defer wg.Done()
			for j := 0; j < 300; j++ {
				v := base*1000 + j
				if got, want := Format(v), strconv.Itoa(v); got != want {
					t.Errorf("Format = %q, want %q", got, want)
					return
				}
			}
		}(i)
	}
	wg.Wait()
}
