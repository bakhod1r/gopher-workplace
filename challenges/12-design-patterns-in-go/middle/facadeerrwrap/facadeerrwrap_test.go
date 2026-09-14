package facadeerrwrap

import (
	"errors"
	"slices"
	"testing"
)

var errDeclined = errors.New("card declined")

func ok(name string, log *[]string) Subsystem {
	return SubsystemFunc{N: name, F: func(job string) error {
		*log = append(*log, name+":"+job)
		return nil
	}}
}

func fails(name string, err error, log *[]string) Subsystem {
	return SubsystemFunc{N: name, F: func(job string) error {
		*log = append(*log, name+":"+job)
		return err
	}}
}

func TestRunSucceeds(t *testing.T) {
	var log []string
	p := NewPipeline(ok("inventory", &log), ok("payment", &log), ok("shipping", &log))

	if err := p.Run("order-1"); err != nil {
		t.Fatalf("Run() error = %v, want nil", err)
	}
	want := []string{"inventory:order-1", "payment:order-1", "shipping:order-1"}
	if !slices.Equal(log, want) {
		t.Errorf("calls = %v, want %v", log, want)
	}
}

func TestRunWrapsWithSubsystemName(t *testing.T) {
	var log []string
	p := NewPipeline(ok("inventory", &log), fails("payment", errDeclined, &log))

	err := p.Run("order-1")
	if err == nil {
		t.Fatal("Run() error = nil, want the payment failure")
	}
	const want = "facadeerrwrap: payment: card declined"
	if err.Error() != want {
		t.Errorf("Run() error = %q, want %q", err.Error(), want)
	}
}

func TestRunKeepsTheOriginalErrorReachable(t *testing.T) {
	var log []string
	p := NewPipeline(fails("payment", errDeclined, &log))

	err := p.Run("order-1")
	if !errors.Is(err, errDeclined) {
		t.Errorf("errors.Is(err, errDeclined) = false for %v: the subsystem error must stay wrapped, not flattened", err)
	}
}

func TestRunStopsAtTheFirstFailure(t *testing.T) {
	var log []string
	p := NewPipeline(ok("inventory", &log), fails("payment", errDeclined, &log), ok("shipping", &log))

	if err := p.Run("order-1"); err == nil {
		t.Fatal("Run() error = nil, want the payment failure")
	}
	want := []string{"inventory:order-1", "payment:order-1"}
	if !slices.Equal(log, want) {
		t.Errorf("calls = %v, want %v: no subsystem runs after a failure", log, want)
	}
}

func TestRunReportsTheFirstFailureOnly(t *testing.T) {
	var log []string
	second := errors.New("disk full")
	p := NewPipeline(fails("payment", errDeclined, &log), fails("shipping", second, &log))

	err := p.Run("j")
	if !errors.Is(err, errDeclined) || errors.Is(err, second) {
		t.Errorf("Run() error = %v, want only the first failure (card declined)", err)
	}
}

func TestRunWithCustomErrorType(t *testing.T) {
	var log []string
	p := NewPipeline(fails("db", &quotaError{Limit: 10}, &log))

	err := p.Run("j")
	var qe *quotaError
	if !errors.As(err, &qe) {
		t.Fatalf("errors.As did not find *quotaError in %v", err)
	}
	if qe.Limit != 10 {
		t.Errorf("Limit = %d, want 10", qe.Limit)
	}
}

type quotaError struct{ Limit int }

func (e *quotaError) Error() string { return "quota exceeded" }

func TestEmptyPipeline(t *testing.T) {
	p := NewPipeline()
	if err := p.Run("j"); err != nil {
		t.Errorf("Run() on an empty pipeline = %v, want nil", err)
	}
	if got := p.Names(); len(got) != 0 {
		t.Errorf("Names() = %v, want empty", got)
	}
}

func TestNames(t *testing.T) {
	var log []string
	p := NewPipeline(ok("inventory", &log), ok("payment", &log))
	want := []string{"inventory", "payment"}
	if got := p.Names(); !slices.Equal(got, want) {
		t.Errorf("Names() = %v, want %v", got, want)
	}
}
