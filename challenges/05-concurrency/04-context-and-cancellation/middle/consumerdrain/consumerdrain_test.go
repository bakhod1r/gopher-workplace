package consumerdrain

import (
	"context"
	"errors"
	"testing"
	"time"
)

var errPoison = errors.New("poison message: cannot decode payload")

func TestDrainQueue(t *testing.T) {
	queue := []string{"order-1", "order-2", "order-3"}

	cases := []struct {
		name          string
		consumer      string // live | cancelled | expired
		messages      []string
		shutdownAt    int // 1-based message whose handler trips shutdown, 0 = never
		failAt        int // 1-based message whose handler fails, 0 = never
		wantProcessed int
		wantErr       error
		wantFetches   int
		wantHandled   int
	}{
		{"queue_is_empty", "live", nil, 0, 0, 0, nil, 1, 0},
		{"drains_whole_queue", "live", queue, 0, 0, 3, nil, 4, 3},
		{"shutdown_while_handling", "live", queue, 2, 0, 2, context.Canceled, 2, 2},
		{"poison_message_stops_consumer", "live", queue, 0, 2, 1, errPoison, 2, 2},
		{"already_shutting_down", "cancelled", queue, 0, 0, 0, context.Canceled, 0, 0},
		{"lease_deadline_expired", "expired", queue, 0, 0, 0, context.DeadlineExceeded, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, shutdown := context.WithCancel(context.Background())
			defer shutdown()
			switch tc.consumer {
			case "cancelled":
				shutdown()
			case "expired":
				var stop context.CancelFunc
				ctx, stop = context.WithTimeout(ctx, 0)
				defer stop()
			}

			fetches := 0
			fetch := func(fctx context.Context) (string, bool) {
				fetches++
				if fetches > len(tc.messages) {
					return "", false
				}
				return tc.messages[fetches-1], true
			}

			handled := 0
			handlerSawErr := error(nil)
			handlerHadDeadline := true
			handle := func(hctx context.Context, message string) error {
				handled++
				if err := hctx.Err(); err != nil {
					handlerSawErr = err
				}
				if _, ok := hctx.Deadline(); !ok {
					handlerHadDeadline = false
				}
				if tc.shutdownAt == handled {
					shutdown()
				}
				if tc.failAt == handled {
					return errPoison
				}
				return nil
			}

			got, err := DrainQueue(ctx, fetch, handle, time.Hour)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("DrainQueue() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.wantProcessed {
				t.Errorf("DrainQueue() processed = %d, want %d", got, tc.wantProcessed)
			}
			if fetches != tc.wantFetches {
				t.Errorf("fetch called %d times, want %d", fetches, tc.wantFetches)
			}
			if handled != tc.wantHandled {
				t.Errorf("handle called %d times, want %d", handled, tc.wantHandled)
			}
			if handled == 0 {
				return
			}
			if handlerSawErr != nil {
				t.Errorf("handler context Err() = %v, want nil — an in-flight message must survive shutdown", handlerSawErr)
			}
			if !handlerHadDeadline {
				t.Error("handler context carried no deadline, want the grace period")
			}
		})
	}
}
