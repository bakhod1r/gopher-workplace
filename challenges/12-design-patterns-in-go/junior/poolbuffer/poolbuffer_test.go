package poolbuffer

import (
	"strings"
	"testing"
)

func TestGetReturnsAnEmptyBufferWithCapacity(t *testing.T) {
	p := NewBufferPool(64)
	b := p.Get()
	if len(b) != 0 {
		t.Errorf("len(Get()) = %d, want 0: Get must return a buffer ready to append to", len(b))
	}
	if cap(b) < 64 {
		t.Errorf("cap(Get()) = %d, want >= 64", cap(b))
	}
}

func TestPutThenGetStillReturnsAnEmptyBuffer(t *testing.T) {
	p := NewBufferPool(32)

	b := p.Get()
	b = append(b, "dirty payload"...)
	p.Put(b)

	got := p.Get()
	if len(got) != 0 {
		t.Errorf("len(Get()) = %d after a Put, want 0: a reused buffer must come back empty", len(got))
	}
	if cap(got) < 32 {
		t.Errorf("cap(Get()) = %d after a Put, want >= 32", cap(got))
	}
}

func TestPutDropsUndersizedBuffers(t *testing.T) {
	p := NewBufferPool(128)

	for range 50 {
		p.Put(make([]byte, 0, 4))
	}
	for range 50 {
		if b := p.Get(); cap(b) < 128 {
			t.Fatalf("cap(Get()) = %d, want >= 128: an undersized buffer must not be pooled", cap(b))
		}
	}
}

func TestPutSurvivesNil(t *testing.T) {
	p := NewBufferPool(16)
	p.Put(nil)
	if b := p.Get(); cap(b) < 16 {
		t.Errorf("cap(Get()) = %d after Put(nil), want >= 16", cap(b))
	}
}

func TestJoin(t *testing.T) {
	p := NewBufferPool(64)

	tests := []struct {
		parts []string
		sep   string
		want  string
	}{
		{nil, ",", ""},
		{[]string{}, ",", ""},
		{[]string{"a"}, ",", "a"},
		{[]string{"a", "b", "c"}, "-", "a-b-c"},
		{[]string{"x", "", "y"}, "/", "x//y"},
		{[]string{"go", "pool"}, "", "gopool"},
	}
	for _, tt := range tests {
		if got := p.Join(tt.parts, tt.sep); got != tt.want {
			t.Errorf("Join(%q, %q) = %q, want %q", tt.parts, tt.sep, got, tt.want)
		}
	}
}

func TestJoinRepeatedlyOverAReusedBuffer(t *testing.T) {
	p := NewBufferPool(8)
	for i := range 100 {
		want := "alpha|beta"
		if got := p.Join([]string{"alpha", "beta"}, "|"); got != want {
			t.Fatalf("iteration %d: Join = %q, want %q: the pooled buffer is carrying data between calls", i, got, want)
		}
	}
}

func TestJoinGrowsBeyondThePoolSize(t *testing.T) {
	p := NewBufferPool(4)
	parts := strings.Split(strings.Repeat("chunk,", 200), ",")
	want := strings.Join(parts, ",")
	if got := p.Join(parts, ","); got != want {
		t.Errorf("Join of a large input = %d bytes, want %d bytes", len(got), len(want))
	}
}
