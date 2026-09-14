package buildergrowbug

import (
	"strconv"
	"strings"
	"testing"
)

var sink string

func TestRenderEmpty(t *testing.T) {
	if got := NewDoc().Render(); got != "" {
		t.Errorf("Render() = %q, want \"\"", got)
	}
}

func TestRenderLines(t *testing.T) {
	if got := NewDoc().Line("a").Line("b").Render(); got != "a\nb\n" {
		t.Errorf("Render() = %q, want \"a\\nb\\n\"", got)
	}
}

func TestRenderKeepsEmptyLines(t *testing.T) {
	if got := NewDoc().Line("a").Line("").Line("b").Render(); got != "a\n\nb\n" {
		t.Errorf("Render() = %q, want \"a\\n\\nb\\n\"", got)
	}
}

func TestLenMatchesRender(t *testing.T) {
	d := NewDoc().Line("alpha").Line("").Line("gamma")
	if got, want := d.Len(), len(d.Render()); got != want {
		t.Errorf("Len() = %d, want %d", got, want)
	}
}

func TestRenderIsRepeatable(t *testing.T) {
	d := NewDoc().Line("a").Line("b")
	if first, second := d.Render(), d.Render(); first != second {
		t.Errorf("Render() twice = %q then %q, want the same document", first, second)
	}
}

func TestRenderLargeDocIsCorrect(t *testing.T) {
	const n = 1000
	d := NewDoc()
	want := make([]string, 0, n)
	for i := range n {
		s := "line-" + strconv.Itoa(i)
		d.Line(s)
		want = append(want, s)
	}
	if got := d.Render(); got != strings.Join(want, "\n")+"\n" {
		t.Error("Render() of a large document does not match the expected text")
	}
}

// TestRenderAllocationsAreFlat is the graded test: Render sits on the response
// path, so its allocation count must not grow with the number of lines.
func TestRenderAllocationsAreFlat(t *testing.T) {
	build := func(n int) *Doc {
		d := NewDoc()
		for i := range n {
			d.Line("line-" + strconv.Itoa(i))
		}
		return d
	}

	for _, n := range []int{1024, 8192} {
		d := build(n)
		got := testing.AllocsPerRun(20, func() { sink = d.Render() })
		if got > 4 {
			t.Errorf("%d lines: allocs = %.0f per Render, want at most 4: rendering must not allocate per line", n, got)
		}
	}
}

func BenchmarkRender(b *testing.B) {
	d := NewDoc()
	for i := range 8192 {
		d.Line("line-" + strconv.Itoa(i))
	}
	b.ResetTimer()
	b.ReportAllocs()
	for b.Loop() {
		sink = d.Render()
	}
}
