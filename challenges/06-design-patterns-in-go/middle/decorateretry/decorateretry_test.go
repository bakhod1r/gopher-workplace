package decorateretry

import (
	"errors"
	"testing"
)

var errBoom = errors.New("boom")

func failingTimes(n int) Op {
	left := n
	return func(req string) (string, error) {
		if left > 0 {
			left--
			return "", errBoom
		}
		return req, nil
	}
}

func TestSucceedsFirstTime(t *testing.T) {
	calls := 0
	got, err := Retry(failingTimes(0), 3, &calls)("x")
	if got != "x" || err != nil {
		t.Fatalf("= %q, %v, want \"x\", nil", got, err)
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1", calls)
	}
}

func TestRetriesUntilSuccess(t *testing.T) {
	calls := 0
	got, err := Retry(failingTimes(2), 5, &calls)("x")
	if got != "x" || err != nil {
		t.Fatalf("= %q, %v, want \"x\", nil", got, err)
	}
	if calls != 3 {
		t.Errorf("calls = %d, want 3", calls)
	}
}

func TestGivesUpAfterAttempts(t *testing.T) {
	calls := 0
	_, err := Retry(failingTimes(99), 3, &calls)("x")
	if !errors.Is(err, ErrGaveUp) {
		t.Errorf("error = %v, want it to match ErrGaveUp", err)
	}
	if !errors.Is(err, errBoom) {
		t.Errorf("error = %v, want it to match the last failure", err)
	}
	if calls != 3 {
		t.Errorf("calls = %d, want 3", calls)
	}
}

func TestPermanentStopsImmediately(t *testing.T) {
	calls := 0
	perm := Op(func(string) (string, error) { return "", Permanent{Err: errBoom} })

	_, err := Retry(perm, 5, &calls)("x")
	if calls != 1 {
		t.Errorf("calls = %d, want 1: a permanent error is not retried", calls)
	}
	if errors.Is(err, ErrGaveUp) {
		t.Errorf("error = %v, want the permanent error itself, not ErrGaveUp", err)
	}
	if !errors.Is(err, errBoom) {
		t.Errorf("error = %v, want it to match the underlying failure", err)
	}
	var p Permanent
	if !errors.As(err, &p) {
		t.Errorf("error = %v, want it to still be a Permanent", err)
	}
}

func TestAttemptsBelowOneMeansOne(t *testing.T) {
	for _, attempts := range []int{0, -3} {
		calls := 0
		_, err := Retry(failingTimes(99), attempts, &calls)("x")
		if calls != 1 {
			t.Errorf("attempts=%d: calls = %d, want 1", attempts, calls)
		}
		if !errors.Is(err, ErrGaveUp) {
			t.Errorf("attempts=%d: error = %v, want ErrGaveUp", attempts, err)
		}
	}
}

func TestNilCounterIsFine(t *testing.T) {
	if _, err := Retry(failingTimes(1), 2, nil)("x"); err != nil {
		t.Errorf("error = %v, want nil", err)
	}
}

func TestRequestIsPassedThrough(t *testing.T) {
	seen := ""
	op := Op(func(req string) (string, error) {
		seen = req
		return req, nil
	})
	if _, err := Retry(op, 2, nil)("payload"); err != nil {
		t.Fatalf("error = %v", err)
	}
	if seen != "payload" {
		t.Errorf("op saw %q, want \"payload\"", seen)
	}
}

func TestDecoratedOpIsReusable(t *testing.T) {
	calls := 0
	retried := Retry(failingTimes(1), 3, &calls)

	if _, err := retried("a"); err != nil {
		t.Fatalf("first call error = %v", err)
	}
	if _, err := retried("b"); err != nil {
		t.Fatalf("second call error = %v", err)
	}
	if calls != 3 {
		t.Errorf("calls = %d, want 3 (2 for the first call, 1 for the second)", calls)
	}
}
