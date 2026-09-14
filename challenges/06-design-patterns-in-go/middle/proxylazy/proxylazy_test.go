package proxylazy

import (
	"errors"
	"testing"
)

func TestConstructorDoesNotBuild(t *testing.T) {
	built := 0
	l := NewLazy(func() (*Report, error) {
		built++
		return &Report{Title: "q3", Rows: 12}, nil
	})
	if built != 0 {
		t.Errorf("build ran %d times during NewLazy, want 0", built)
	}
	if l.Built() {
		t.Error("Built() = true before the first use, want false")
	}
}

func TestFirstGetBuilds(t *testing.T) {
	built := 0
	l := NewLazy(func() (*Report, error) {
		built++
		return &Report{Title: "q3", Rows: 12}, nil
	})

	r, err := l.Get()
	if err != nil {
		t.Fatalf("Get() error = %v, want nil", err)
	}
	if r.Title != "q3" || r.Rows != 12 {
		t.Errorf("Get() = %+v, want {q3 12}", *r)
	}
	if built != 1 {
		t.Errorf("build ran %d times, want 1", built)
	}
	if !l.Built() {
		t.Error("Built() = false after a successful Get, want true")
	}
}

func TestBuildRunsOnlyOnce(t *testing.T) {
	built := 0
	l := NewLazy(func() (*Report, error) {
		built++
		return &Report{Title: "q3", Rows: built}, nil
	})

	first, _ := l.Get()
	for range 4 {
		got, err := l.Get()
		if err != nil {
			t.Fatalf("Get() error = %v, want nil", err)
		}
		if got != first {
			t.Fatalf("Get() returned a different *Report (%+v vs %+v); the subject must be built once and reused", *got, *first)
		}
	}
	if built != 1 {
		t.Errorf("build ran %d times, want 1", built)
	}
}

var errBuild = errors.New("scan failed")

func TestFailedBuildIsNotRemembered(t *testing.T) {
	built := 0
	fail := true
	l := NewLazy(func() (*Report, error) {
		built++
		if fail {
			return nil, errBuild
		}
		return &Report{Title: "q3", Rows: 7}, nil
	})

	if _, err := l.Get(); !errors.Is(err, errBuild) {
		t.Fatalf("Get() error = %v, want errBuild", err)
	}
	if l.Built() {
		t.Error("Built() = true after a failed build, want false")
	}
	if _, err := l.Get(); !errors.Is(err, errBuild) {
		t.Fatalf("second Get() error = %v, want errBuild", err)
	}
	if built != 2 {
		t.Errorf("build ran %d times, want 2: a failed build must be retried", built)
	}

	fail = false
	r, err := l.Get()
	if err != nil || r.Rows != 7 {
		t.Fatalf("Get() after recovery = %v, %v, want a report with 7 rows", r, err)
	}
	if _, _ = l.Get(); built != 3 {
		t.Errorf("build ran %d times, want 3: the successful build must now be reused", built)
	}
}

func TestRows(t *testing.T) {
	built := 0
	l := NewLazy(func() (*Report, error) {
		built++
		return &Report{Title: "q3", Rows: 12}, nil
	})

	n, err := l.Rows()
	if n != 12 || err != nil {
		t.Errorf("Rows() = %d, %v, want 12, nil", n, err)
	}
	if _, _ = l.Rows(); built != 1 {
		t.Errorf("build ran %d times across two Rows calls, want 1", built)
	}
}

func TestRowsReportsBuildError(t *testing.T) {
	l := NewLazy(func() (*Report, error) { return nil, errBuild })

	n, err := l.Rows()
	if n != 0 || !errors.Is(err, errBuild) {
		t.Errorf("Rows() = %d, %v, want 0, errBuild", n, err)
	}
}

func TestReset(t *testing.T) {
	built := 0
	l := NewLazy(func() (*Report, error) {
		built++
		return &Report{Title: "q3", Rows: built}, nil
	})

	first, _ := l.Get()
	l.Reset()
	if l.Built() {
		t.Error("Built() = true after Reset, want false")
	}
	second, _ := l.Get()
	if second == first {
		t.Error("Get() after Reset returned the old *Report, want a freshly built one")
	}
	if built != 2 {
		t.Errorf("build ran %d times, want 2", built)
	}

	l.Reset()
	l.Reset() // resetting twice, and before any build, must be harmless
	if l.Built() {
		t.Error("Built() = true after a second Reset, want false")
	}
}

func TestWarmGetDoesNotAllocate(t *testing.T) {
	l := NewLazy(func() (*Report, error) { return &Report{Title: "q3", Rows: 12}, nil })
	if _, err := l.Get(); err != nil {
		t.Fatal(err)
	}

	allocs := testing.AllocsPerRun(1000, func() {
		if _, err := l.Get(); err != nil {
			t.Fatal(err)
		}
	})
	if allocs > 0 {
		t.Errorf("a warm Get allocated %.1f times per call, want 0: after the first build it is a field read", allocs)
	}
}
