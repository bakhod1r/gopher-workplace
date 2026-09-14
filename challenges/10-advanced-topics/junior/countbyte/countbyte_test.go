package countbyte

import "testing"

func TestCount(t *testing.T) {
	cases := []struct {
		in   string
		c    byte
		want int
	}{
		{"banana", 'a', 3},
		{"banana", 'z', 0},
		{"", 'a', 0},
		{"aaa", 'a', 3},
		{"abc", 'c', 1},
	}
	for _, tc := range cases {
		if got := Count([]byte(tc.in), tc.c); got != tc.want {
			t.Errorf("Count(%q, %q) = %d, want %d", tc.in, tc.c, got, tc.want)
		}
	}
}

func TestCountNil(t *testing.T) {
	if got := Count(nil, 'a'); got != 0 {
		t.Errorf("Count(nil) = %d, want 0", got)
	}
}

func TestCountNoAlloc(t *testing.T) {
	b := []byte("a long enough line with several a bytes in it")
	if n := testing.AllocsPerRun(200, func() { Count(b, 'a') }); n != 0 {
		t.Errorf("allocs = %v, want 0", n)
	}
}
