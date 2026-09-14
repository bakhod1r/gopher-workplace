package cutlast

import (
	"testing"
	"unsafe"
)

func TestCutLast(t *testing.T) {
	cases := []struct {
		in            string
		sep           byte
		before, after string
		found         bool
	}{
		{"a/b/c", '/', "a/b", "c", true},
		{"abc", '/', "abc", "", false},
		{"/abc", '/', "", "abc", true},
		{"abc/", '/', "abc", "", true},
		{"", '/', "", "", false},
		{"/", '/', "", "", true},
	}
	for _, tc := range cases {
		b, a, ok := CutLast(tc.in, tc.sep)
		if b != tc.before || a != tc.after || ok != tc.found {
			t.Errorf("CutLast(%q) = %q, %q, %v, want %q, %q, %v",
				tc.in, b, a, ok, tc.before, tc.after, tc.found)
		}
	}
}

func TestCutLastSharesStorage(t *testing.T) {
	s := "a/bc"
	_, after, _ := CutLast(s, '/')
	want := (*byte)(unsafe.Add(unsafe.Pointer(unsafe.StringData(s)), 2))
	if unsafe.StringData(after) != want {
		t.Error("after is a copy; substrings must share s")
	}
}

func TestCutLastNoAlloc(t *testing.T) {
	s := "some/long/path/to/a/file"
	if n := testing.AllocsPerRun(200, func() { CutLast(s, '/') }); n != 0 {
		t.Errorf("allocs = %v, want 0: slicing a string does not copy", n)
	}
}
