package factorynilifacebug

import (
	"errors"
	"testing"
)

func TestLogReporter(t *testing.T) {
	r, err := New("log")
	if err != nil {
		t.Fatalf("New error = %v", err)
	}
	if got := r.Report("started"); got != "log: started" {
		t.Errorf("Report = %q, want \"log: started\"", got)
	}
}

func TestNullReporter(t *testing.T) {
	r, err := New("null")
	if err != nil {
		t.Fatalf("New error = %v", err)
	}
	if got := r.Report("started"); got != "" {
		t.Errorf("Report = %q, want \"\"", got)
	}
}

func TestUnknownKindReportsError(t *testing.T) {
	_, err := New("syslog")
	if !errors.Is(err, ErrUnknownKind) {
		t.Errorf("error = %v, want ErrUnknownKind", err)
	}
}

func TestUnknownKindReturnsNilReporter(t *testing.T) {
	r, _ := New("syslog")
	if r != nil {
		t.Errorf("reporter = %#v, want an interface that compares equal to nil", r)
	}
}

func TestCallerNilCheckProtectsAgainstPanic(t *testing.T) {
	defer func() {
		if rec := recover(); rec != nil {
			t.Fatalf("a caller's nil check did not protect it: %v", rec)
		}
	}()

	r, err := New("syslog")
	if err != nil && r == nil {
		return // the documented shape: nothing to call
	}
	_ = r.Report("boom")
}

func TestReportAllSkipsFailedConstructions(t *testing.T) {
	log, _ := New("log")
	broken, _ := New("syslog")

	got := ReportAll([]Reporter{log, broken}, "x")
	if len(got) != 1 || got[0] != "log: x" {
		t.Errorf("ReportAll = %v, want [\"log: x\"]", got)
	}
}

func TestEveryUnknownKindIsNil(t *testing.T) {
	for _, kind := range []string{"", "syslog", "SYSLOG", "log "} {
		if r, _ := New(kind); r != nil {
			t.Errorf("New(%q) returned a non-nil interface", kind)
		}
	}
}
