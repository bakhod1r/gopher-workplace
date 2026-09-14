package dnsfirstwin

import (
	"context"
	"errors"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

var errResolver = errors.New("resolver returned SERVFAIL")

func cancelled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// lookup answers on "ok-*" resolvers, fails on "dead-*" resolvers, and hangs
// on "slow-*" resolvers until the shared context is cancelled.
func lookup(ctx context.Context, resolver, name string) (string, error) {
	switch {
	case strings.HasPrefix(resolver, "ok-"):
		return resolver + ":1.2.3.4", nil
	case strings.HasPrefix(resolver, "slow-"):
		<-ctx.Done()
		return "", ctx.Err()
	default:
		return "", errResolver
	}
}

func TestFirstAnswer(t *testing.T) {
	live := context.Background()

	cases := []struct {
		name      string
		ctx       context.Context
		resolvers []string
		want      string
		wantErr   error
	}{
		{"winner_after_failures", live, []string{"dead-a", "dead-b", "ok-c"}, "ok-c:1.2.3.4", nil},
		{"winner_beside_slow", live, []string{"slow-a", "ok-b"}, "ok-b:1.2.3.4", nil},
		{"single_resolver", live, []string{"ok-only"}, "ok-only:1.2.3.4", nil},
		{"all_failed", live, []string{"dead-a", "dead-b"}, "", ErrAllResolversFailed},
		{"none_configured", live, nil, "", ErrAllResolversFailed},
		{"query_abandoned", cancelled(), []string{"ok-a"}, "", context.Canceled},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := FirstAnswer(tc.ctx, "svc", tc.resolvers, lookup)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("FirstAnswer() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("FirstAnswer() = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestFirstAnswerLeavesNoResolverBehind drives a race that several resolvers
// win at once. Only one answer can be returned; the others must still be
// allowed to finish instead of being abandoned mid-send.
func TestFirstAnswerLeavesNoResolverBehind(t *testing.T) {
	const n = 32

	resolvers := make([]string, n)
	for i := range resolvers {
		resolvers[i] = "ok-" + strconv.Itoa(i)
	}

	before := runtime.NumGoroutine()

	got, err := FirstAnswer(context.Background(), "svc", resolvers, lookup)
	if err != nil {
		t.Fatalf("FirstAnswer() error = %v", err)
	}
	if !strings.HasPrefix(got, "ok-") {
		t.Fatalf("FirstAnswer() = %q, want an answer from one of the resolvers", got)
	}

	deadline := time.Now().Add(3 * time.Second)
	for {
		runtime.Gosched()
		if runtime.NumGoroutine() <= before+1 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("resolver goroutines still running 3s after the winner: %d before, %d now — the losers were abandoned mid-send",
				before, runtime.NumGoroutine())
		}
	}
}
