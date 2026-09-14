package compositecount

import "testing"

func sample() *Dir {
	return NewDir("root",
		File{"top.txt"},
		NewDir("sub",
			File{"a.bin"},
			NewDir("deep", File{"b.bin"}, File{"c.bin"}),
		),
		NewDir("empty"),
	)
}

func TestLeafCounts(t *testing.T) {
	if got := CountFiles(File{"a"}); got != 1 {
		t.Errorf("CountFiles(File) = %d, want 1", got)
	}
	if got := CountDirs(File{"a"}); got != 0 {
		t.Errorf("CountDirs(File) = %d, want 0", got)
	}
}

func TestEmptyDir(t *testing.T) {
	d := NewDir("d")
	if got := CountFiles(d); got != 0 {
		t.Errorf("CountFiles(empty dir) = %d, want 0", got)
	}
	if got := CountDirs(d); got != 1 {
		t.Errorf("CountDirs(empty dir) = %d, want 1: the directory itself counts", got)
	}
}

func TestNilNode(t *testing.T) {
	if got := CountFiles(nil); got != 0 {
		t.Errorf("CountFiles(nil) = %d, want 0", got)
	}
	if got := CountDirs(nil); got != 0 {
		t.Errorf("CountDirs(nil) = %d, want 0", got)
	}
	files, dirs := Count(nil)
	if files != 0 || dirs != 0 {
		t.Errorf("Count(nil) = %d, %d, want 0, 0", files, dirs)
	}
}

func TestNestedTree(t *testing.T) {
	tree := sample()
	if got := CountFiles(tree); got != 4 {
		t.Errorf("CountFiles = %d, want 4", got)
	}
	if got := CountDirs(tree); got != 4 {
		t.Errorf("CountDirs = %d, want 4 (root, sub, deep, empty)", got)
	}
}

func TestCountReportsBoth(t *testing.T) {
	files, dirs := Count(sample())
	if files != 4 || dirs != 4 {
		t.Errorf("Count = %d files, %d dirs, want 4, 4", files, dirs)
	}
}

func TestCountAgreesWithTheSingleCounters(t *testing.T) {
	cases := []Node{
		nil,
		File{"a"},
		NewDir("d"),
		NewDir("d", File{"a"}),
		sample(),
		NewDir("chain", NewDir("a", NewDir("b", NewDir("c", File{"leaf"})))),
	}
	for _, n := range cases {
		files, dirs := Count(n)
		if want := CountFiles(n); files != want {
			t.Errorf("Count files = %d, CountFiles = %d: they must agree", files, want)
		}
		if want := CountDirs(n); dirs != want {
			t.Errorf("Count dirs = %d, CountDirs = %d: they must agree", dirs, want)
		}
	}
}

func TestDeepChain(t *testing.T) {
	tree := NewDir("chain", NewDir("a", NewDir("b", NewDir("c", File{"leaf"}))))
	files, dirs := Count(tree)
	if files != 1 || dirs != 4 {
		t.Errorf("Count = %d, %d, want 1, 4", files, dirs)
	}
}

func TestFilesUnderADirAreNotDirs(t *testing.T) {
	d := NewDir("root", File{"a"}, File{"b"}, File{"c"})
	files, dirs := Count(d)
	if files != 3 {
		t.Errorf("files = %d, want 3", files)
	}
	if dirs != 1 {
		t.Errorf("dirs = %d, want 1: only root is a directory", dirs)
	}
}
