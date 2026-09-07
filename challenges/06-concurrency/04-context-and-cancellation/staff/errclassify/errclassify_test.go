package errclassify

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func expired() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Nanosecond)
	defer cancel()
	<-ctx.Done()
	return ctx.Err()
}

func cancelled() error {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx.Err()
}

func TestClassifyBareErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want Kind
	}{
		{"nil", nil, KindNone},
		{"deadline", expired(), KindTimeout},
		{"cancel", cancelled(), KindCanceled},
		{"backend", ErrBackend, KindOther},
		{"unrelated", errors.New("boom"), KindOther},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Classify(tc.err); got != tc.want {
				t.Fatalf("Classify(%v) = %d, want %d", tc.err, got, tc.want)
			}
		})
	}
}

// TestClassifyWrappedErrors is the discriminator: by the time an error reaches
// the retry layer, every layer below has added its own context.
func TestClassifyWrappedErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want Kind
	}{
		{"wrapped_deadline", fmt.Errorf("shard 7: query users: %w", expired()), KindTimeout},
		{"wrapped_cancel", fmt.Errorf("shard 7: query users: %w", cancelled()), KindCanceled},
		{"wrapped_backend", fmt.Errorf("shard 7: %w", ErrBackend), KindOther},
		{"double_wrapped_deadline",
			fmt.Errorf("request: %w", fmt.Errorf("shard 7: %w", expired())), KindTimeout},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Classify(tc.err)
			if got != tc.want {
				t.Fatalf("Classify(%q) = %d, want %d — a wrapped error must still be "+
					"recognised, or a timeout gets treated as a client cancellation",
					tc.err, got, tc.want)
			}
		})
	}
}

// TestJoinedErrorsAreClassified covers errors.Join, which the fan-out layer uses
// to report several shard failures at once.
func TestJoinedErrorsAreClassified(t *testing.T) {
	joined := errors.Join(ErrBackend, expired())

	if got := Classify(joined); got != KindTimeout {
		t.Fatalf("Classify(joined) = %d, want %d", got, KindTimeout)
	}
}

// TestCancellationWinsOverPlainErrors pins the precedence the retry layer
// depends on: a cancelled request must never be retried.
func TestCancellationWinsOverPlainErrors(t *testing.T) {
	err := fmt.Errorf("shard 7: %w", fmt.Errorf("%w: %w", ErrBackend, cancelled()))

	if got := Classify(err); got != KindCanceled {
		t.Fatalf("Classify(%q) = %d, want %d — the request was cancelled, so retrying "+
			"it is load nobody asked for", err, got, KindCanceled)
	}
}
