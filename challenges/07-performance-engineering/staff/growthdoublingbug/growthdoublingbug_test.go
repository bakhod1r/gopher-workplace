package growthdoublingbug

import "testing"

func TestAppendsProduceTheRightBytes(t *testing.T) {
	b := NewBuffer()
	b.AppendString("hello, ")
	b.Append([]byte("world"))
	if got := b.String(); got != "hello, world" {
		t.Errorf("String = %q, want %q", got, "hello, world")
	}
	if b.Len() != 12 {
		t.Errorf("Len = %d, want 12", b.Len())
	}
}

func TestOneLargeAppendFits(t *testing.T) {
	b := NewBuffer()
	b.Append(make([]byte, 100000))
	if b.Len() != 100000 {
		t.Errorf("Len = %d, want 100000", b.Len())
	}
	if b.Cap() < 100000 {
		t.Errorf("Cap = %d, want at least 100000", b.Cap())
	}
}

func TestResetKeepsCapacity(t *testing.T) {
	b := NewBuffer()
	b.AppendString("hello")
	c := b.Cap()
	b.Reset()
	if b.Len() != 0 || b.Cap() != c {
		t.Errorf("after Reset: Len = %d, Cap = %d, want 0 and %d", b.Len(), b.Cap(), c)
	}
}

func TestCopyingIsAmortisedLinear(t *testing.T) {
	const n = 100000
	b := NewBuffer()
	one := []byte{'x'}
	for i := 0; i < n; i++ {
		b.Append(one)
	}
	if b.Len() != n {
		t.Fatalf("Len = %d, want %d", b.Len(), n)
	}
	if b.BytesCopied > 4*n {
		t.Errorf("BytesCopied = %d for %d bytes appended, want at most %d — the buffer grows by a fixed increment, so every reallocation recopies the whole record", b.BytesCopied, n, 4*n)
	}
}

func TestGrowCountIsLogarithmic(t *testing.T) {
	const n = 100000
	b := NewBuffer()
	for i := 0; i < n; i++ {
		b.AppendString("y")
	}
	if b.Grows > 40 {
		t.Errorf("Grows = %d for %d bytes appended, want at most 40 — capacity is not doubling", b.Grows, n)
	}
}

func TestEmptyBuffer(t *testing.T) {
	b := NewBuffer()
	if b.Len() != 0 || b.String() != "" || b.Grows != 0 || b.BytesCopied != 0 {
		t.Errorf("fresh buffer is not empty")
	}
}
