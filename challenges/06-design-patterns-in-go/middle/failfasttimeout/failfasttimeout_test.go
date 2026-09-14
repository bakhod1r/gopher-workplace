package failfasttimeout

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

var errStep = errors.New("step failed")

// ok is a step that completes immediately.
func ok(name string, ran ...*atomic.Int64) Step {
	return Step{Name: name, Run: func(context.Context) error {
		for _, c := range ran {
			c.Add(1)
		}
		return nil
	}}
}

// sleeps for d, or until the context is done — a well-behaved slow step.
func slow(name string, d time.Duration) Step {
	return Step{Name: name, Run: func(ctx context.Context) error {
		select {
		case <-time.After(d):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}}
}

func bad(name string) Step {
	return Step{Name: name, Run: func(context.Context) error { return errStep }}
}

func TestRunsEveryStepInOrder(t *testing.T) {
	var order []string
	step := func(n string) Step {
		return Step{Name: n, Run: func(context.Context) error {
			order = append(order, n)
			return nil
		}}
	}

	res, err := New(time.Second, step("a"), step("b"), step("c")).Run(context.Background())
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if !slices.Equal(order, []string{"a", "b", "c"}) {
		t.Errorf("order = %v, want [a b c]", order)
	}
	if !slices.Equal(res.Completed, []string{"a", "b", "c"}) {
		t.Errorf("Completed = %v, want [a b c]", res.Completed)
	}
	if res.Failed != "" {
		t.Errorf("Failed = %q, want empty", res.Failed)
	}
}

func TestRejectsNonPositiveBudget(t *testing.T) {
	var ran atomic.Int64

	for _, budget := range []time.Duration{0, -time.Second} {
		res, err := New(budget, ok("a", &ran)).Run(context.Background())
		if !errors.Is(err, ErrNoBudget) {
			t.Errorf("budget %v: err = %v, want ErrNoBudget", budget, err)
		}
		if len(res.Completed) != 0 {
			t.Errorf("budget %v: Completed = %v, want none", budget, res.Completed)
		}
	}
	if ran.Load() != 0 {
		t.Errorf("steps ran %d times, want 0: an invalid budget must fail before any work", ran.Load())
	}
}

func TestRejectsEmptyPipeline(t *testing.T) {
	if _, err := New(time.Second).Run(context.Background()); !errors.Is(err, ErrNoSteps) {
		t.Errorf("err = %v, want ErrNoSteps", err)
	}
}

func TestStepErrorStopsThePipeline(t *testing.T) {
	var after atomic.Int64

	res, err := New(time.Second, ok("a"), bad("b"), ok("c", &after)).Run(context.Background())

	if !errors.Is(err, errStep) {
		t.Errorf("err = %v, want errStep", err)
	}
	if res.Failed != "b" {
		t.Errorf("Failed = %q, want %q", res.Failed, "b")
	}
	if !slices.Equal(res.Completed, []string{"a"}) {
		t.Errorf("Completed = %v, want [a]", res.Completed)
	}
	if after.Load() != 0 {
		t.Error("a step after the failure ran; the pipeline must stop at the first error")
	}
}

func TestBudgetIsSharedAcrossSteps(t *testing.T) {
	var third atomic.Int64

	start := time.Now()
	res, err := New(60*time.Millisecond,
		slow("a", 40*time.Millisecond),
		slow("b", 40*time.Millisecond),
		ok("c", &third),
	).Run(context.Background())
	elapsed := time.Since(start)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
	if res.Failed != "b" {
		t.Errorf("Failed = %q, want %q: the second step is where the shared budget ran out", res.Failed, "b")
	}
	if !slices.Equal(res.Completed, []string{"a"}) {
		t.Errorf("Completed = %v, want [a]", res.Completed)
	}
	if third.Load() != 0 {
		t.Error("the third step ran after the deadline expired")
	}
	if elapsed > 400*time.Millisecond {
		t.Errorf("run took %v: the budget is per call, not per step", elapsed)
	}
}

func TestStepsAfterExpiryDoNotStart(t *testing.T) {
	var later atomic.Int64

	// The first step consumes the whole budget and returns nil; the pipeline
	// must still refuse to start the next one.
	consume := Step{Name: "a", Run: func(ctx context.Context) error {
		<-ctx.Done()
		return nil
	}}

	res, err := New(30*time.Millisecond, consume, ok("b", &later)).Run(context.Background())

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded", err)
	}
	if later.Load() != 0 {
		t.Error("a step started with no budget left")
	}
	if res.Failed != "b" {
		t.Errorf("Failed = %q, want %q: the step that could not be started", res.Failed, "b")
	}
	if !slices.Equal(res.Completed, []string{"a"}) {
		t.Errorf("Completed = %v, want [a]", res.Completed)
	}
}

func TestAlreadyCancelledContextRunsNothing(t *testing.T) {
	var ran atomic.Int64
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	res, err := New(time.Second, ok("a", &ran)).Run(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
	if ran.Load() != 0 {
		t.Error("a step ran under an already cancelled context")
	}
	if res.Failed != "a" {
		t.Errorf("Failed = %q, want %q", res.Failed, "a")
	}
}

func TestCallerDeadlineWinsWhenTighter(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err := New(5*time.Second, slow("a", 2*time.Second)).Run(ctx)
	elapsed := time.Since(start)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want context.DeadlineExceeded", err)
	}
	if elapsed > time.Second {
		t.Errorf("run took %v: a caller's deadline is a ceiling, not something to extend", elapsed)
	}
}

func TestStepsSeeTheDeadline(t *testing.T) {
	var seen time.Duration
	probe := Step{Name: "a", Run: func(ctx context.Context) error {
		seen = Remaining(ctx)
		return nil
	}}

	if _, err := New(200*time.Millisecond, probe).Run(context.Background()); err != nil {
		t.Fatalf("err = %v", err)
	}
	if seen <= 0 || seen > 200*time.Millisecond {
		t.Errorf("Remaining inside the step = %v, want a positive value within the budget", seen)
	}
}

func TestRemainingNoDeadline(t *testing.T) {
	if got := Remaining(context.Background()); got != -1 {
		t.Errorf("Remaining = %v, want -1", got)
	}
}

func TestRemainingExpired(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	time.Sleep(5 * time.Millisecond)

	if got := Remaining(ctx); got != 0 {
		t.Errorf("Remaining = %v, want 0 (never negative)", got)
	}
}

func TestRunIsRepeatable(t *testing.T) {
	p := New(time.Second, ok("a"), ok("b"))

	for i := range 3 {
		res, err := p.Run(context.Background())
		if err != nil {
			t.Fatalf("run %d: err = %v", i, err)
		}
		if !slices.Equal(res.Completed, []string{"a", "b"}) {
			t.Fatalf("run %d: Completed = %v, want [a b]", i, res.Completed)
		}
	}
}
