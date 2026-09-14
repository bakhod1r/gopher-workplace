package poolnoresetbug

import (
	"reflect"
	"testing"
)

func TestRenderFirstCall(t *testing.T) {
	p := &BufferPool{}
	if got := Render(p, "a", "1"); got != "a=1" {
		t.Errorf("Render = %q, want %q", got, "a=1")
	}
}

func TestRenderReusedBufferIsEmpty(t *testing.T) {
	p := &BufferPool{}
	Render(p, "a", "1")
	if got := Render(p, "b", "2"); got != "b=2" {
		t.Errorf("Render = %q, want %q — the recycled buffer still held the previous payload", got, "b=2")
	}
}

func TestRenderAll(t *testing.T) {
	p := &BufferPool{}
	got := RenderAll(p, []string{"a", "b", "c"}, []string{"1", "2", "3"})
	want := []string{"a=1", "b=2", "c=3"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("RenderAll = %v, want %v", got, want)
	}
}

func TestGetKeepsCapacity(t *testing.T) {
	p := &BufferPool{}
	b := p.Get()
	b = append(b, make([]byte, 200)...)
	p.Put(b)
	got := p.Get()
	if len(got) != 0 {
		t.Errorf("Get length = %d, want 0", len(got))
	}
	if cap(got) < 200 {
		t.Errorf("Get capacity = %d, want the recycled capacity of at least 200", cap(got))
	}
}

func TestGetOnEmptyPool(t *testing.T) {
	p := &BufferPool{}
	b := p.Get()
	if len(b) != 0 || cap(b) != 64 {
		t.Errorf("Get = len %d cap %d, want len 0 cap 64", len(b), cap(b))
	}
}
