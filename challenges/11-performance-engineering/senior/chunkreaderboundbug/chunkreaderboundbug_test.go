package chunkreaderboundbug

import (
	"bytes"
	"testing"
)

func chunkStrings(cs [][]byte) []string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		out = append(out, string(c))
	}
	return out
}

func eq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestChunksKeepsTheRemainder(t *testing.T) {
	got := chunkStrings(Chunks([]byte("abcde"), 2))
	want := []string{"ab", "cd", "e"}
	if !eq(got, want) {
		t.Errorf("Chunks = %v, want %v — the short final chunk is data, not slack", got, want)
	}
}

func TestChunksExactMultiple(t *testing.T) {
	got := chunkStrings(Chunks([]byte("abcd"), 2))
	want := []string{"ab", "cd"}
	if !eq(got, want) {
		t.Errorf("Chunks = %v, want %v", got, want)
	}
}

func TestChunksSizeLargerThanData(t *testing.T) {
	got := chunkStrings(Chunks([]byte("ab"), 10))
	want := []string{"ab"}
	if !eq(got, want) {
		t.Errorf("Chunks = %v, want %v", got, want)
	}
}

func TestChunksCoverEveryByte(t *testing.T) {
	data := []byte("hello world!!")
	var joined []byte
	for _, c := range Chunks(data, 5) {
		joined = append(joined, c...)
	}
	if !bytes.Equal(joined, data) {
		t.Errorf("chunks joined to %q, want %q — no byte may be dropped", joined, data)
	}
}

func TestChunksZeroSize(t *testing.T) {
	got := Chunks([]byte("abc"), 0)
	if got == nil || len(got) != 0 {
		t.Errorf("Chunks = %v, want empty non-nil slice", got)
	}
}

func TestChunksEmptyData(t *testing.T) {
	got := Chunks(nil, 4)
	if got == nil || len(got) != 0 {
		t.Errorf("Chunks = %v, want empty non-nil slice", got)
	}
}
