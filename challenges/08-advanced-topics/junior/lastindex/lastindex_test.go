package lastindex

import "testing"

func TestLastIndex(t *testing.T) {
	cases := []struct {
		in   string
		c    byte
		want int
	}{
		{"abcb", 'b', 3},
		{"abc", 'a', 0},
		{"abc", 'z', -1},
		{"", 'a', -1},
		{"aaa", 'a', 2},
	}
	for _, tc := range cases {
		if got := LastIndex([]byte(tc.in), tc.c); got != tc.want {
			t.Errorf("LastIndex(%q, %q) = %d, want %d", tc.in, tc.c, got, tc.want)
		}
	}
}

func TestLastIndexNil(t *testing.T) {
	if got := LastIndex(nil, 'a'); got != -1 {
		t.Errorf("LastIndex(nil) = %d, want -1", got)
	}
}

func TestLastIndexNoAlloc(t *testing.T) {
	b := []byte("hello world")
	if n := testing.AllocsPerRun(100, func() { LastIndex(b, 'o') }); n != 0 {
		t.Errorf("allocs = %v, want 0: scanning must not allocate", n)
	}
}
