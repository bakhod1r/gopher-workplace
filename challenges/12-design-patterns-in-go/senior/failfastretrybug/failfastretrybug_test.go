package failfastretrybug

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

var (
	errTimeout = errors.New("timeout")
	errAuth    = errors.New("bad credentials")
)

func policy(max int) Policy {
	return Policy{MaxAttempts: max, Backoff: 10 * time.Millisecond, Sleep: func(time.Duration) {}}
}

func TestSucceedsFirstTry(t *testing.T) {
	res, err := Retry(policy(3), func(int) error { return nil })

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if res.Attempts != 1 {
		t.Errorf("Attempts = %d, want 1", res.Attempts)
	}
	if len(res.Slept) != 0 {
		t.Errorf("Slept = %v, want none", res.Slept)
	}
}

func TestRetriesATransientFailure(t *testing.T) {
	res, err := Retry(policy(5), func(attempt int) error {
		if attempt < 3 {
			return errTimeout
		}
		return nil
	})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if res.Attempts != 3 {
		t.Errorf("Attempts = %d, want 3", res.Attempts)
	}
	if len(res.Slept) != 2 {
		t.Errorf("Slept = %v, want two waits", res.Slept)
	}
}

func TestExhaustsOnTransientFailure(t *testing.T) {
	res, err := Retry(policy(4), func(int) error { return errTimeout })

	if !errors.Is(err, ErrExhausted) {
		t.Errorf("err = %v, want ErrExhausted", err)
	}
	if !errors.Is(err, errTimeout) {
		t.Errorf("err = %v, want the last error to still be reachable", err)
	}
	if res.Attempts != 4 {
		t.Errorf("Attempts = %d, want 4", res.Attempts)
	}
}

func TestPermanentFailureIsNotRetried(t *testing.T) {
	res, err := Retry(policy(5), func(int) error { return Permanent(errAuth) })

	if res.Attempts != 1 {
		t.Errorf("Attempts = %d, want 1: a permanent failure must not be retried", res.Attempts)
	}
	if !errors.Is(err, errAuth) {
		t.Errorf("err = %v, want errAuth", err)
	}
}

func TestPermanentFailureIsNotWrappedInExhausted(t *testing.T) {
	_, err := Retry(policy(5), func(int) error { return Permanent(errAuth) })

	if errors.Is(err, ErrExhausted) {
		t.Error("a refusal was reported as exhaustion; the caller cannot tell them apart")
	}
}

func TestPermanentFailureDoesNotSleep(t *testing.T) {
	slept := 0
	p := policy(5)
	p.Sleep = func(time.Duration) { slept++ }

	res, _ := Retry(p, func(int) error { return Permanent(errAuth) })

	if slept != 0 {
		t.Errorf("slept %d times, want 0", slept)
	}
	if len(res.Slept) != 0 {
		t.Errorf("Slept = %v, want none", res.Slept)
	}
}

func TestPermanentFailureMidwayStopsImmediately(t *testing.T) {
	res, err := Retry(policy(6), func(attempt int) error {
		if attempt < 3 {
			return errTimeout
		}
		return Permanent(errAuth)
	})

	if res.Attempts != 3 {
		t.Errorf("Attempts = %d, want 3: stop at the attempt that refuses", res.Attempts)
	}
	if !errors.Is(err, errAuth) {
		t.Errorf("err = %v, want errAuth", err)
	}
	if errors.Is(err, ErrExhausted) {
		t.Error("a refusal was reported as exhaustion")
	}
}

func TestWrappedPermanentFailureIsRecognised(t *testing.T) {
	res, err := Retry(policy(5), func(int) error {
		return fmt.Errorf("calling billing: %w", Permanent(errAuth))
	})

	if res.Attempts != 1 {
		t.Errorf("Attempts = %d, want 1: the marker survives wrapping", res.Attempts)
	}
	if !errors.Is(err, errAuth) {
		t.Errorf("err = %v, want errAuth reachable", err)
	}
}

func TestIsPermanent(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"plain", errTimeout, false},
		{"marked", Permanent(errAuth), true},
		{"wrapped", fmt.Errorf("call: %w", Permanent(errAuth)), true},
		{"nil", nil, false},
	}

	for _, c := range cases {
		if got := IsPermanent(c.err); got != c.want {
			t.Errorf("%s: IsPermanent = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestPermanentOfNil(t *testing.T) {
	if err := Permanent(nil); err != nil {
		t.Errorf("Permanent(nil) = %v, want nil", err)
	}
}

func TestSuccessAfterAPermanentLookingRecovery(t *testing.T) {
	// A transient error whose message mentions "permanent" is still transient:
	// the marker is what counts, not the text.
	res, err := Retry(policy(3), func(attempt int) error {
		if attempt == 1 {
			return errors.New("permanent-ish blip")
		}
		return nil
	})

	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if res.Attempts != 2 {
		t.Errorf("Attempts = %d, want 2", res.Attempts)
	}
}

func TestBackoffIsRecordedBetweenAttempts(t *testing.T) {
	var waited []time.Duration
	p := policy(3)
	p.Sleep = func(d time.Duration) { waited = append(waited, d) }

	Retry(p, func(int) error { return errTimeout })

	if len(waited) != 2 {
		t.Errorf("waited %v, want two waits for three attempts", waited)
	}
	for _, d := range waited {
		if d != p.Backoff {
			t.Errorf("wait = %v, want %v", d, p.Backoff)
		}
	}
}

func TestSingleAttemptPolicy(t *testing.T) {
	res, err := Retry(policy(1), func(int) error { return errTimeout })

	if res.Attempts != 1 {
		t.Errorf("Attempts = %d, want 1", res.Attempts)
	}
	if !errors.Is(err, ErrExhausted) {
		t.Errorf("err = %v, want ErrExhausted", err)
	}
	if len(res.Slept) != 0 {
		t.Errorf("Slept = %v, want none", res.Slept)
	}
}
