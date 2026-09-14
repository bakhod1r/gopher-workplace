package commandqueuebug

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"
)

var errBoom = errors.New("boom")

// recorder builds commands that append their label to a shared log every time they
// run, so a test can see re-execution rather than infer it.
type recorder struct {
	log []string
}

func (r *recorder) ok(label string) Command {
	return CommandFunc(func() error {
		r.log = append(r.log, label)
		return nil
	})
}

// failsOnce fails the first time it runs and succeeds afterwards.
func (r *recorder) failsOnce(label string) Command {
	tries := 0
	return CommandFunc(func() error {
		r.log = append(r.log, label)
		tries++
		if tries == 1 {
			return errBoom
		}
		return nil
	})
}

func TestRunExecutesInOrder(t *testing.T) {
	var r recorder
	var q Queue
	q.Add(r.ok("a"), nil, r.ok("b"), r.ok("c"))

	if got := q.Pending(); got != 3 {
		t.Fatalf("Pending() = %d, want 3 (nil commands are not queued)", got)
	}
	n, err := q.Run()
	if n != 3 || err != nil {
		t.Fatalf("Run() = (%d, %v), want (3, nil)", n, err)
	}
	if want := []string{"a", "b", "c"}; !slices.Equal(r.log, want) {
		t.Errorf("log = %v, want %v", r.log, want)
	}
	if got := q.Pending(); got != 0 {
		t.Errorf("Pending() = %d, want 0", got)
	}
}

func TestRunOnEmptyQueue(t *testing.T) {
	var q Queue
	n, err := q.Run()
	if n != 0 || err != nil {
		t.Errorf("Run() = (%d, %v), want (0, nil)", n, err)
	}
}

func TestRunStopsAtTheFirstFailure(t *testing.T) {
	var r recorder
	var q Queue
	q.Add(r.ok("a"), r.failsOnce("b"), r.ok("c"))

	n, err := q.Run()
	if n != 1 || !errors.Is(err, errBoom) {
		t.Fatalf("Run() = (%d, %v), want (1, boom)", n, err)
	}
	if want := []string{"a", "b"}; !slices.Equal(r.log, want) {
		t.Fatalf("log = %v, want %v (the run stops at the failure; c must not run)", r.log, want)
	}
	if got := q.Pending(); got != 2 {
		t.Errorf("Pending() = %d, want 2 (the failing command and everything behind it stay queued)", got)
	}
}

// TestRequeueDoesNotReexecuteSucceededCommands is the correctness core: a command
// that already succeeded is a spent side effect and must never run again.
func TestRequeueDoesNotReexecuteSucceededCommands(t *testing.T) {
	var r recorder
	var q Queue
	q.Add(r.ok("a"), r.ok("b"), r.failsOnce("c"), r.ok("d"))

	if _, err := q.Run(); !errors.Is(err, errBoom) {
		t.Fatalf("first Run() error = %v, want boom", err)
	}
	if _, err := q.Run(); err != nil {
		t.Fatalf("second Run() error = %v, want nil", err)
	}

	want := []string{"a", "b", "c", "c", "d"}
	if !slices.Equal(r.log, want) {
		t.Errorf("execution log = %v, want %v\n(only the command that failed may be retried; a requeue must resume at the failure, not restart from the front — every extra entry here is a duplicated side effect)",
			r.log, want)
	}
}

func TestRunReturnsPerCallCount(t *testing.T) {
	var r recorder
	var q Queue
	q.Add(r.ok("a"), r.ok("b"), r.failsOnce("c"), r.ok("d"))

	if n, _ := q.Run(); n != 2 {
		t.Errorf("first Run() count = %d, want 2 (a and b)", n)
	}
	if n, _ := q.Run(); n != 2 {
		t.Errorf("second Run() count = %d, want 2 (c and d)", n)
	}
}

func TestDrainRetriesUntilEmpty(t *testing.T) {
	var r recorder
	var q Queue
	q.Add(r.ok("a"), r.failsOnce("b"), r.failsOnce("c"), r.ok("d"))

	total, err := q.Drain(10)
	if err != nil {
		t.Fatalf("Drain() error = %v, want nil", err)
	}
	if got := q.Pending(); got != 0 {
		t.Fatalf("Pending() = %d, want 0", got)
	}
	want := []string{"a", "b", "b", "c", "c", "d"}
	if !slices.Equal(r.log, want) {
		t.Errorf("execution log = %v, want %v", r.log, want)
	}
	if total != 4 {
		t.Errorf("Drain() total = %d, want 4 (the count of commands that succeeded, not of attempts)", total)
	}
}

func TestDrainOutOfAttempts(t *testing.T) {
	var r recorder
	var q Queue
	q.Add(r.failsOnce("a"), r.failsOnce("b"), r.failsOnce("c"))

	total, err := q.Drain(2)
	if !errors.Is(err, errBoom) {
		t.Errorf("Drain(2) error = %v, want boom (attempts ran out with work left)", err)
	}
	if q.Pending() == 0 {
		t.Error("Pending() = 0, want work still queued")
	}
	if total == 0 {
		t.Error("Drain(2) total = 0, want the commands it did execute")
	}
}

func TestDrainWithNoAttempts(t *testing.T) {
	var r recorder
	var q Queue
	q.Add(r.ok("a"))
	if _, err := q.Drain(0); !errors.Is(err, ErrEmpty) {
		t.Errorf("Drain(0) error = %v, want ErrEmpty", err)
	}
	if len(r.log) != 0 {
		t.Errorf("log = %v, want nothing executed", r.log)
	}
}

func TestDrainOnEmptyQueue(t *testing.T) {
	var q Queue
	total, err := q.Drain(3)
	if total != 0 || err != nil {
		t.Errorf("Drain() = (%d, %v), want (0, nil)", total, err)
	}
}

// work is a fixed, non-trivial cost per execution, so duplicated executions show up
// as wall-clock time rather than only as a counter.
//
//go:noinline
func work(seed uint64) uint64 {
	h := seed
	for range 300 {
		h ^= h << 13
		h ^= h >> 7
		h ^= h << 17
	}
	return h
}

var sink uint64

// buildFlaky queues n commands, each of which fails the first time it is attempted
// and succeeds on the next, counting every attempt into execs. Draining it
// correctly costs exactly 2n attempts; restarting from the front on every requeue
// costs O(n²).
func buildFlaky(n int, execs *int) *Queue {
	q := &Queue{}
	for i := range n {
		tries := 0
		q.Add(CommandFunc(func() error {
			sink += work(uint64(i) + 1)
			*execs++
			tries++
			if tries == 1 {
				return errBoom
			}
			return nil
		}))
	}
	return q
}

// TestDrainCostIsLinear is the graded test — the difficulty dial.
//
// Every queued command fails once, so a correct queue performs exactly 2n
// executions no matter how large n is: each attempt resumes at the command that
// failed. A queue that restarts from the front re-runs the whole succeeded prefix
// on every attempt, which is quadratic — and, worse, every one of those repeats is
// a duplicated real-world side effect.
//
// The dial is measured at two sizes: doubling n must roughly double the cost, not
// quadruple it.
func TestDrainCostIsLinear(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping the scale dial in -short mode")
	}

	const (
		small        = 1500
		large        = 3000
		ceilingSmall = 60 * time.Millisecond
		ceilingLarge = 120 * time.Millisecond
	)

	measure := func(n int) (time.Duration, int, int, error) {
		execs := 0
		q := buildFlaky(n, &execs)
		start := time.Now()
		total, err := q.Drain(n + 2)
		return time.Since(start), execs, total, err
	}

	check := func(n int, ceiling time.Duration, extra string) time.Duration {
		t.Helper()
		d, execs, total, err := measure(n)
		if err != nil {
			t.Fatalf("Drain(%d commands) error = %v, want nil", n, err)
		}
		if want := 2 * n; execs != want {
			t.Fatalf("draining %d flaky commands attempted %d executions, want exactly %d (each command runs once to fail and once to succeed; the %d extra attempts are duplicated side effects)",
				n, execs, want, execs-want)
		}
		if total != n {
			t.Fatalf("Drain reported %d successful executions, want %d", total, n)
		}
		if d > ceiling {
			t.Errorf("draining %d commands took %v, want under %v%s", n, d, ceiling, extra)
		}
		return d
	}

	dSmall := check(small, ceilingSmall, "")
	check(large, ceilingLarge,
		fmt.Sprintf(": doubling the queue must roughly double the work, not quadruple it (%v at n=%d)", dSmall, small))
}
