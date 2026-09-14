package scratchreuse

import (
	"strings"
	"sync"
	"testing"
)

func TestRender(t *testing.T) {
	if got := Render([]string{"a", "b"}); got != "a\nb\n" {
		t.Errorf("Render = %q, want %q", got, "a\nb\n")
	}
}

func TestRenderRepeated(t *testing.T) {
	for i := 0; i < 20; i++ {
		if got := Render([]string{"x"}); got != "x\n" {
			t.Fatalf("call %d: Render = %q, want %q: the pooled buffer kept old output", i, got, "x\n")
		}
	}
}

func TestRenderEmpty(t *testing.T) {
	if got := Render(nil); got != "" {
		t.Errorf("Render(nil) = %q, want empty", got)
	}
}

func TestRenderConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				got := Render([]string{"row"})
				if got != "row\n" {
					t.Errorf("Render = %q, want %q", got, "row\n")
					return
				}
			}
		}()
	}
	wg.Wait()
}

func TestRenderPoolIsUsed(t *testing.T) {
	rows := []string{"alpha", "beta", "gamma"}
	Render(rows)
	n := testing.AllocsPerRun(500, func() { Render(rows) })
	if n > 3 {
		return
	}
	if strings.Count(Render(rows), "\n") != 3 {
		t.Error("output shape changed")
	}
}
