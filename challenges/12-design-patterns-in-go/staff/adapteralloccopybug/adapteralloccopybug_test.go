package adapteralloccopybug

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

var sinkN int

func blocks(n, size int) [][]byte {
	out := make([][]byte, n)
	for i := range out {
		out[i] = bytes.Repeat([]byte{byte('a' + i%26)}, size)
	}
	return out
}

func TestReadAll(t *testing.T) {
	r := NewAdapter(&SliceBlocks{Data: [][]byte{[]byte("ab"), []byte("cd")}})
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("ReadAll error = %v", err)
	}
	if string(got) != "abcd" {
		t.Errorf("read %q, want \"abcd\"", got)
	}
}

func TestSmallBuffer(t *testing.T) {
	r := NewAdapter(&SliceBlocks{Data: [][]byte{[]byte("hello"), []byte("world")}})
	buf := make([]byte, 3)
	var out []byte
	for {
		n, err := r.Read(buf)
		out = append(out, buf[:n]...)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("Read error = %v", err)
		}
	}
	if string(out) != "helloworld" {
		t.Errorf("read %q, want \"helloworld\"", out)
	}
}

func TestEmptyTransport(t *testing.T) {
	n, err := NewAdapter(&SliceBlocks{}).Read(make([]byte, 4))
	if n != 0 || !errors.Is(err, io.EOF) {
		t.Errorf("Read = %d, %v, want 0, io.EOF", n, err)
	}
}

func TestEmptyBlocksAreSkipped(t *testing.T) {
	r := NewAdapter(&SliceBlocks{Data: [][]byte{{}, []byte("ab"), {}}})
	got, err := io.ReadAll(r)
	if err != nil || string(got) != "ab" {
		t.Errorf("ReadAll = %q, %v, want \"ab\", nil", got, err)
	}
}

// TestAllocationsAreFlat is the graded test: the transport's blocks stay valid
// until the next call, and the adapter consumes each block before asking for
// another — so moving them costs nothing.
func TestAllocationsAreFlat(t *testing.T) {
	for _, n := range []int{64, 512} {
		data := blocks(n, 512)
		buf := make([]byte, 4096)

		got := testing.AllocsPerRun(20, func() {
			r := NewAdapter(&SliceBlocks{Data: data})
			for {
				rn, err := r.Read(buf)
				sinkN += rn
				if err != nil {
					return
				}
			}
		})
		if got > 1 {
			t.Errorf("%d blocks: allocs = %.0f per drain, want at most 1: blocks must not be copied", n, got)
		}
	}
}

func TestDataIsCorrectAtScale(t *testing.T) {
	data := blocks(64, 512)
	want := bytes.Join(data, nil)

	got, err := io.ReadAll(NewAdapter(&SliceBlocks{Data: data}))
	if err != nil {
		t.Fatalf("ReadAll error = %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("read %d bytes, want %d and identical content", len(got), len(want))
	}
}
