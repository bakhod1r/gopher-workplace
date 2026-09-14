package pricesnapshot

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

// waitLimit bounds every wait in this file: running out is reported as a
// failure, never left to hang.
const waitLimit = 2 * time.Second

// settle yields until cond holds, failing the test instead of hanging.
func settle(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		runtime.Gosched()
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestQuote(t *testing.T) {
	cases := []struct {
		name    string
		want    Snapshot
		wantErr error
	}{
		{"priced", Snapshot{Price: 42, Source: "engine"}, nil},
		{"zero_price", Snapshot{Price: 0, Source: "engine"}, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Quote(context.Background(), func() Snapshot { return tc.want })
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Quote() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("Quote() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestCancelledQuoteDoesNotReadTheSnapshot is the core regression: the caller
// has already given up when the pricing goroutine publishes its snapshot, so
// the cancellation path must not read that variable at all. Reading it is a
// data race and can hand back a half-built quote.
func TestCancelledQuoteDoesNotReadTheSnapshot(t *testing.T) {
	const rounds = 2000

	base := runtime.NumGoroutine()
	late := Snapshot{Price: 99, Source: "late"}

	for i := 0; i < rounds; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // the caller is gone before the price is computed

		got, err := Quote(ctx, func() Snapshot { return late })

		switch {
		case err == nil:
			// The engine won the race; its snapshot is properly published.
			if got != late {
				t.Fatalf("round %d: Quote() = %+v, want %+v", i, got, late)
			}
		case errors.Is(err, context.Canceled):
			if got != (Snapshot{}) {
				t.Fatalf("round %d: Quote() = %+v on the cancellation path, want the zero "+
					"Snapshot: the pricing goroutine's write had not been published", i, got)
			}
		default:
			t.Fatalf("round %d: Quote() error = %v, want nil or context.Canceled", i, err)
		}
	}

	settle(t, "the pricing goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}

// TestQuoteAtScale keeps the happy path honest under repetition.
func TestQuoteAtScale(t *testing.T) {
	const quotes = 100_000

	base := runtime.NumGoroutine()
	for i := 0; i < quotes; i++ {
		got, err := Quote(context.Background(), func() Snapshot {
			return Snapshot{Price: i, Source: "engine"}
		})
		if err != nil {
			t.Fatalf("quote %d: error = %v, want nil", i, err)
		}
		if got.Price != i {
			t.Fatalf("quote %d: Price = %d, want %d", i, got.Price, i)
		}
	}

	settle(t, "the pricing goroutines to exit",
		func() bool { return runtime.NumGoroutine() <= base+8 })
}
