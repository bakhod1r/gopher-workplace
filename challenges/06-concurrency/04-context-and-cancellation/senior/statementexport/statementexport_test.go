package statementexport

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errRendererBusy = errors.New("renderer busy")

// ticker is always ready, so a correct implementation never blocks on the
// backoff and a defective one cannot hang the test either.
func ticker() <-chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}

func liveRequest() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func abandonedRequest() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func expiredRequest() (context.Context, context.CancelFunc) {
	return context.WithDeadline(context.Background(), time.Unix(0, 0))
}

// renderer fails the first failFirst attempts and reports its context error
// first, like a real rendering client.
func renderer(failFirst int, calls *int) Render {
	return func(ctx context.Context) (string, error) {
		*calls++
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if *calls <= failFirst {
			return "", errRendererBusy
		}
		return "statement-2026-08.pdf", nil
	}
}

// abandoningRenderer fails, and the customer gives up while it does.
func abandoningRenderer(giveUp context.CancelFunc, calls *int) Render {
	return func(ctx context.Context) (string, error) {
		*calls++
		if err := ctx.Err(); err != nil {
			return "", err
		}
		giveUp()
		return "", errRendererBusy
	}
}

func TestGenerateStatement(t *testing.T) {
	cases := []struct {
		name       string
		request    func() (context.Context, context.CancelFunc)
		attempts   int
		failFirst  int
		abandoning bool
		want       string
		wantErr    error
		wantCalls  int
	}{
		{"first_attempt_works", liveRequest, 3, 0, false, "statement-2026-08.pdf", nil, 1},
		{"third_attempt_works", liveRequest, 3, 2, false, "statement-2026-08.pdf", nil, 3},
		{"attempts_exhausted", liveRequest, 2, 5, false, "", errRendererBusy, 2},
		{"no_attempts", liveRequest, 0, 0, false, "", nil, 0},
		{"request_already_abandoned", abandonedRequest, 3, 0, false, "", context.Canceled, 1},
		{"request_expired", expiredRequest, 3, 0, false, "", context.DeadlineExceeded, 1},
		{"abandoned_between_attempts", liveRequest, 3, 0, true, "", context.Canceled, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.request()
			defer cancel()

			calls := 0
			render := renderer(tc.failFirst, &calls)
			if tc.abandoning {
				render = abandoningRenderer(cancel, &calls)
			}

			got, err := GenerateStatement(ctx, tc.attempts, ticker(), render)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("GenerateStatement() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("GenerateStatement() = %q, want %q", got, tc.want)
			}
			if calls != tc.wantCalls {
				t.Errorf("renderer called %d times, want %d", calls, tc.wantCalls)
			}
		})
	}
}
