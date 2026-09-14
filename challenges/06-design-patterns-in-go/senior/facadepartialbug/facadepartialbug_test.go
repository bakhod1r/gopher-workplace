package facadepartialbug

import (
	"errors"
	"slices"
	"testing"
)

var errBoom = errors.New("provider rejected the request")

// grant adds n to the quota; its undo subtracts n.
func grant(n int) Step {
	return Step{
		Name: "grant",
		Apply: func(a *Account) error {
			a.Quota += n
			a.Log = append(a.Log, "apply grant")
			return nil
		},
		Undo: func(a *Account) {
			a.Quota -= n
			a.Log = append(a.Log, "undo grant")
		},
	}
}

// multiply scales the quota by n; its undo divides by n.
func multiply(n int) Step {
	return Step{
		Name: "multiply",
		Apply: func(a *Account) error {
			a.Quota *= n
			a.Log = append(a.Log, "apply multiply")
			return nil
		},
		Undo: func(a *Account) {
			a.Quota /= n
			a.Log = append(a.Log, "undo multiply")
		},
	}
}

func boom() Step {
	return Step{
		Name: "notify",
		Apply: func(a *Account) error {
			a.Log = append(a.Log, "apply notify")
			return errBoom
		},
		Undo: func(a *Account) {
			a.Log = append(a.Log, "undo notify")
		},
	}
}

func TestRunAppliesEveryStep(t *testing.T) {
	acct := &Account{}
	p := NewProvisioner(grant(10), multiply(3))

	if err := p.Run(acct); err != nil {
		t.Fatalf("Run() error = %v, want nil", err)
	}
	if acct.Quota != 30 {
		t.Errorf("Quota = %d, want 30", acct.Quota)
	}
	want := []string{"apply grant", "apply multiply"}
	if !slices.Equal(acct.Log, want) {
		t.Errorf("log = %v, want %v", acct.Log, want)
	}
}

func TestRollbackRestoresTheOriginalState(t *testing.T) {
	acct := &Account{}
	p := NewProvisioner(grant(10), multiply(3), boom())

	err := p.Run(acct)
	if !errors.Is(err, errBoom) {
		t.Fatalf("Run() error = %v, want the notify failure", err)
	}
	if acct.Quota != 0 {
		t.Errorf("Quota = %d after rollback, want 0: the steps are not independent, so they must be undone in reverse", acct.Quota)
	}
}

func TestRollbackRunsInReverseOrder(t *testing.T) {
	acct := &Account{}
	p := NewProvisioner(grant(10), multiply(3), boom())

	if err := p.Run(acct); err == nil {
		t.Fatal("Run() error = nil, want the notify failure")
	}
	want := []string{
		"apply grant", "apply multiply", "apply notify",
		"undo multiply", "undo grant",
	}
	if !slices.Equal(acct.Log, want) {
		t.Errorf("log = %v, want %v", acct.Log, want)
	}
}

func TestFailingStepIsNotUndone(t *testing.T) {
	acct := &Account{}
	p := NewProvisioner(grant(5), boom())

	if err := p.Run(acct); err == nil {
		t.Fatal("Run() error = nil, want the notify failure")
	}
	if slices.Contains(acct.Log, "undo notify") {
		t.Errorf("log = %v: the failing step never applied, so it must not be undone", acct.Log)
	}
}

func TestFirstStepFailsUndoesNothing(t *testing.T) {
	acct := &Account{Quota: 7}
	p := NewProvisioner(boom(), grant(10))

	if err := p.Run(acct); !errors.Is(err, errBoom) {
		t.Fatalf("Run() error = %v, want the notify failure", err)
	}
	if acct.Quota != 7 {
		t.Errorf("Quota = %d, want 7 untouched", acct.Quota)
	}
	want := []string{"apply notify"}
	if !slices.Equal(acct.Log, want) {
		t.Errorf("log = %v, want %v", acct.Log, want)
	}
}

func TestErrorNamesTheStep(t *testing.T) {
	acct := &Account{}
	p := NewProvisioner(boom())

	err := p.Run(acct)
	const want = "facadepartialbug: notify: provider rejected the request"
	if err == nil || err.Error() != want {
		t.Errorf("Run() error = %v, want %q", err, want)
	}
}

func TestEmptyProvisioner(t *testing.T) {
	acct := &Account{Quota: 3}
	if err := NewProvisioner().Run(acct); err != nil {
		t.Errorf("Run() on no steps = %v, want nil", err)
	}
	if acct.Quota != 3 {
		t.Errorf("Quota = %d, want 3", acct.Quota)
	}
}
