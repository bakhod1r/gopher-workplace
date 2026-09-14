package trimprefix

import (
	"testing"
	"unsafe"
)

func TestTrimPrefix(t *testing.T) {
	cases := []struct{ in, prefix, want string }{
		{"id=7", "id=", "7"},
		{"id=7", "no", "id=7"},
		{"ab", "abc", "ab"},
		{"abc", "abc", ""},
		{"abc", "", "abc"},
	}
	for _, tc := range cases {
		got := TrimPrefix([]byte(tc.in), []byte(tc.prefix))
		if string(got) != tc.want {
			t.Errorf("TrimPrefix(%q, %q) = %q, want %q", tc.in, tc.prefix, got, tc.want)
		}
	}
}

func TestTrimPrefixIsAView(t *testing.T) {
	b := []byte("id=7")
	got := TrimPrefix(b, []byte("id="))
	if unsafe.SliceData(got) != &b[3] {
		t.Error("result is a copy; it must point into b")
	}
}

func TestTrimPrefixNoAlloc(t *testing.T) {
	b := []byte("id=7")
	p := []byte("id=")
	if n := testing.AllocsPerRun(100, func() { TrimPrefix(b, p) }); n != 0 {
		t.Errorf("allocs = %v, want 0: reslicing does not allocate", n)
	}
}
