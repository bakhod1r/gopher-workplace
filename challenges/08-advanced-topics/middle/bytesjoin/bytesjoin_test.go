package bytesjoin

import "testing"

func TestJoin(t *testing.T) {
	got := Join([][]byte{[]byte("a"), []byte("bc"), []byte("")}, ',')
	if string(got) != "a,bc," {
		t.Errorf("Join = %q, want %q", got, "a,bc,")
	}
}

func TestJoinEdges(t *testing.T) {
	if got := Join(nil, ','); len(got) != 0 {
		t.Errorf("Join(nil) = %q, want empty", got)
	}
	if got := Join([][]byte{[]byte("solo")}, ','); string(got) != "solo" {
		t.Errorf("Join(one) = %q, want %q: no separator", got, "solo")
	}
}

var sink []byte

func TestJoinOneAlloc(t *testing.T) {
	parts := [][]byte{[]byte("alpha"), []byte("beta"), []byte("gamma"), []byte("delta")}
	n := testing.AllocsPerRun(200, func() { sink = Join(parts, ',') })
	if n != 1 {
		t.Errorf("allocs = %v, want 1: size the result up front", n)
	}
}

func TestJoinExactCapacity(t *testing.T) {
	parts := [][]byte{[]byte("aa"), []byte("bbb")}
	got := Join(parts, '-')
	if cap(got) != len(got) {
		t.Errorf("cap = %d, len = %d: the result was over- or under-sized", cap(got), len(got))
	}
}
