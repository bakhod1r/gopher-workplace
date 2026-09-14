package facadetimeoutbug

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var errRefused = errors.New("quota refused")

// answersIn is a subsystem that takes d to answer and honours cancellation.
func answersIn(name string, d time.Duration, calls *atomic.Int64) Service {
	return ServiceFunc{N: name, F: func(ctx context.Context) error {
		if calls != nil {
			calls.Add(1)
		}
		select {
		case <-time.After(d):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}}
}

// wedged is a subsystem that never answers on its own; only the context ends it.
func wedged(name string, calls *atomic.Int64) Service {
	return ServiceFunc{N: name, F: func(ctx context.Context) error {
		if calls != nil {
			calls.Add(1)
		}
		<-ctx.Done()
		return ctx.Err()
	}}
}

func refuses(name string, err error, calls *atomic.Int64) Service {
	return ServiceFunc{N: name, F: func(ctx context.Context) error {
		if calls != nil {
			calls.Add(1)
		}
		return err
	}}
}

func TestRunSucceedsWhenEveryoneAnswers(t *testing.T) {
	var calls atomic.Int64
	g := NewGateway(200*time.Millisecond,
		answersIn("auth", 10*time.Millisecond, &calls),
		answersIn("quota", 10*time.Millisecond, &calls),
		answersIn("audit", 10*time.Millisecond, &calls),
	)

	if err := g.Run(context.Background()); err != nil {
		t.Fatalf("Run() error = %v, want nil", err)
	}
	if calls.Load() != 3 {
		t.Errorf("subsystems called %d times, want 3", calls.Load())
	}
}

func TestRunReportsASubsystemsOwnError(t *testing.T) {
	err := NewGateway(200*time.Millisecond,
		answersIn("auth", time.Millisecond, nil),
		refuses("quota", errRefused, nil),
	).Run(context.Background())

	if err == nil {
		t.Fatal("Run() error = nil, want the quota refusal")
	}
	if !errors.Is(err, errRefused) {
		t.Errorf("errors.Is(err, errRefused) = false for %v", err)
	}
	if want := "facadetimeoutbug: quota: quota refused"; err.Error() != want {
		t.Errorf("Run() error = %q, want %q", err.Error(), want)
	}
}

func TestFailuresAreJoinedInSubsystemOrder(t *testing.T) {
	a := errors.New("a down")
	b := errors.New("b down")

	err := NewGateway(200*time.Millisecond,
		refuses("alpha", a, nil),
		answersIn("mid", time.Millisecond, nil),
		refuses("beta", b, nil),
	).Run(context.Background())

	want := fmt.Sprintf("facadetimeoutbug: alpha: %v\nfacadetimeoutbug: beta: %v", a, b)
	if err == nil || err.Error() != want {
		t.Errorf("Run() error = %v, want %q", err, want)
	}
}

func TestCallerDeadlineIsStillHonoured(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	g := NewGateway(10*time.Second, wedged("auth", nil))

	start := time.Now()
	err := g.Run(ctx)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("Run() error = nil, want the caller's deadline")
	}
	if elapsed > 500*time.Millisecond {
		t.Errorf("Run() took %v, want ~50ms: no subsystem may outlive the caller's deadline", elapsed)
	}
}

func TestEmptyGateway(t *testing.T) {
	if err := NewGateway(time.Second).Run(context.Background()); err != nil {
		t.Errorf("Run() error = %v, want nil", err)
	}
}

// TestOneWedgedSubsystemDoesNotStallTheCall is the graded test: with a 100ms
// per-subsystem budget, a subsystem that never answers must cost about 100ms and
// nothing more, and the subsystems queued behind it must still run.
func TestOneWedgedSubsystemDoesNotStallTheCall(t *testing.T) {
	const perCall = 100 * time.Millisecond
	const ceiling = 400 * time.Millisecond

	var calls atomic.Int64
	g := NewGateway(perCall,
		answersIn("auth", 5*time.Millisecond, &calls),
		wedged("quota", &calls),
		answersIn("audit", 5*time.Millisecond, &calls),
	)

	// The caller is willing to wait a long time; the per-subsystem budget, not
	// the caller, is what must end the wedged call.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	start := time.Now()
	err := g.Run(ctx)
	elapsed := time.Since(start)

	if err == nil {
		t.Fatal("Run() error = nil, want the quota timeout")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("errors.Is(err, context.DeadlineExceeded) = false for %v: an overrun is a deadline, not a cancellation", err)
	}
	if want := "facadetimeoutbug: quota:"; !strings.Contains(err.Error(), want) {
		t.Errorf("Run() error = %q, want it to name %q", err.Error(), want)
	}
	if calls.Load() != 3 {
		t.Errorf("subsystems called %d times, want 3: audit is queued behind quota and must still run", calls.Load())
	}
	if elapsed > ceiling {
		t.Errorf("Run() took %v with a %v per-subsystem budget, want under %v: the wedged subsystem was given the caller's whole deadline",
			elapsed, perCall, ceiling)
	}
}
