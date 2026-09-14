package failfastdeps

import (
	"errors"
	"strings"
	"testing"
	"time"
)

type recordLogger struct{ lines []string }

func (l *recordLogger) Log(line string) { l.lines = append(l.lines, line) }

type mapStore struct {
	m     map[string]string
	reads int
}

func (s *mapStore) Get(key string) (string, bool) {
	s.reads++
	v, ok := s.m[key]
	return v, ok
}

var epoch = time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)

func fullDeps() (Deps, *recordLogger, *mapStore) {
	l := &recordLogger{}
	s := &mapStore{m: map[string]string{"name": "billing"}}
	return Deps{Logger: l, Store: s, Clock: func() time.Time { return epoch }}, l, s
}

func TestStartWithEveryDependency(t *testing.T) {
	d, l, _ := fullDeps()

	svc, err := Start(d)
	if err != nil {
		t.Fatalf("Start = %v, want no error", err)
	}
	if svc == nil {
		t.Fatal("Start returned a nil service with no error")
	}
	if !svc.Started().Equal(epoch) {
		t.Errorf("Started = %v, want %v from the injected clock", svc.Started(), epoch)
	}
	if svc.Name() != "billing" {
		t.Errorf("Name = %q, want %q", svc.Name(), "billing")
	}
	if len(l.lines) != 1 || l.lines[0] != "started" {
		t.Errorf("log lines = %v, want exactly [started]", l.lines)
	}
}

func TestMissingDependencyIsRefused(t *testing.T) {
	tests := []struct {
		name  string
		strip func(*Deps)
		want  string
	}{
		{"no logger", func(d *Deps) { d.Logger = nil }, "Logger"},
		{"no store", func(d *Deps) { d.Store = nil }, "Store"},
		{"no clock", func(d *Deps) { d.Clock = nil }, "Clock"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, _, _ := fullDeps()
			tt.strip(&d)

			svc, err := Start(d)
			if svc != nil {
				t.Errorf("Start returned a service despite the missing %s", tt.want)
			}
			if err == nil {
				t.Fatalf("Start = nil error, want the missing %s reported", tt.want)
			}
			if !errors.Is(err, ErrMissingDependency) {
				t.Errorf("error %v does not match ErrMissingDependency", err)
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error %q does not name the missing dependency %q", err, tt.want)
			}
		})
	}
}

func TestEveryMissingDependencyIsReportedAtOnce(t *testing.T) {
	_, err := Start(Deps{})
	if err == nil {
		t.Fatal("Start(Deps{}) = nil error, want all three dependencies reported")
	}

	msg := err.Error()
	prev := -1
	for _, name := range []string{"Logger", "Store", "Clock"} {
		i := strings.Index(msg, name)
		if i < 0 {
			t.Fatalf("error %q does not name %q: report every missing dependency, not just the first", msg, name)
		}
		if i < prev {
			t.Errorf("error %q lists the dependencies out of field order", msg)
		}
		prev = i
	}
}

func TestErrorsAsRecoversTheName(t *testing.T) {
	d, _, _ := fullDeps()
	d.Store = nil

	_, err := Start(d)

	var mde *MissingDepError
	if !errors.As(err, &mde) {
		t.Fatalf("Start error = %v, want a *MissingDepError in the chain", err)
	}
	if mde.Name != "Store" {
		t.Errorf("MissingDepError.Name = %q, want %q", mde.Name, "Store")
	}
}

func TestNoDependencyIsTouchedWhenOneIsMissing(t *testing.T) {
	l := &recordLogger{}
	s := &mapStore{m: map[string]string{"name": "billing"}}
	clockReads := 0

	_, err := Start(Deps{Logger: l, Store: s, Clock: nil})
	if err == nil {
		t.Fatal("Start = nil error, want the missing Clock reported")
	}

	if len(l.lines) != 0 {
		t.Errorf("logger was called %v during a failed Start: validate before you use anything", l.lines)
	}
	if s.reads != 0 {
		t.Errorf("store was read %d times during a failed Start, want 0", s.reads)
	}
	if clockReads != 0 {
		t.Errorf("clock was read %d times, want 0", clockReads)
	}
}

func TestClockIsReadOnceAtStart(t *testing.T) {
	reads := 0
	d, _, _ := fullDeps()
	d.Clock = func() time.Time {
		reads++
		return epoch.Add(time.Duration(reads) * time.Second)
	}

	svc, err := Start(d)
	if err != nil {
		t.Fatalf("Start = %v, want no error", err)
	}
	if reads != 1 {
		t.Errorf("clock read %d times during Start, want exactly 1", reads)
	}
	before := svc.Started()
	if got := svc.Started(); !got.Equal(before) {
		t.Errorf("Started is not stable: %v then %v", before, got)
	}
}

func TestUnnamedFallback(t *testing.T) {
	d, _, _ := fullDeps()
	d.Store = &mapStore{m: map[string]string{}}

	svc, err := Start(d)
	if err != nil {
		t.Fatalf("Start = %v, want no error", err)
	}
	if svc.Name() != "unnamed" {
		t.Errorf("Name = %q, want %q", svc.Name(), "unnamed")
	}
}
