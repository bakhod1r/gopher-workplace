package chunkreaderboundbug

import (
	"bytes"
	"reflect"
	"testing"
)

func TestExactMultiple(t *testing.T) {
	got := Chunks([]byte("abcd"), 2)
	want := []string{"ab", "cd"}
	for i := range want {
		if !bytes.Equal(got[i], []byte(want[i])) {
			t.Errorf("Chunks[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestShortFinalChunkOnSlicedInput(t *testing.T) {
	backing := []byte("abcdeXXXXX")
	data := backing[:5] // len 5, cap 10
	if got := ChunkSizes(data, 2); !reflect.DeepEqual(got, []int{2, 2, 1}) {
		t.Errorf("ChunkSizes = %v, want [2 2 1] — the last chunk read past len(data)", got)
	}
	last := Chunks(data, 2)[2]
	if !bytes.Equal(last, []byte("e")) {
		t.Errorf("last chunk = %q, want %q", last, "e")
	}
}

func TestCountBytesEqualsInputLength(t *testing.T) {
	backing := make([]byte, 100)
	data := backing[:37]
	if got := CountBytes(data, 8); got != 37 {
		t.Errorf("CountBytes = %d, want 37", got)
	}
}

func TestSizeLargerThanData(t *testing.T) {
	backing := []byte("abcXXXX")
	data := backing[:3]
	if got := ChunkSizes(data, 10); !reflect.DeepEqual(got, []int{3}) {
		t.Errorf("ChunkSizes = %v, want [3]", got)
	}
}

func TestEmptyAndNonPositiveSize(t *testing.T) {
	if got := Chunks(nil, 4); len(got) != 0 {
		t.Errorf("Chunks(nil, 4) = %v, want none", got)
	}
	if got := Chunks([]byte("ab"), 0); got != nil {
		t.Errorf("Chunks(_, 0) = %v, want nil", got)
	}
}
