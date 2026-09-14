package chaincontextbug

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestFirstClaimWins(t *testing.T) {
	c := New(
		LimitHandler{Route: "cash", Max: 100},
		LimitHandler{Route: "wire", Max: 10_000},
	)

	got, ok, err := c.Handle(context.Background(), Request{Kind: "pay", Amount: 50})
	want := Response{Route: "cash", Charge: 50}
	if err != nil || !ok || got != want {
		t.Errorf("Handle(50) = %+v, %v, %v, want %+v, true, nil", got, ok, err, want)
	}
}

func TestFallsThroughToALaterHandler(t *testing.T) {
	c := New(
		LimitHandler{Route: "cash", Max: 100},
		LimitHandler{Route: "wire", Max: 10_000},
	)

	got, ok, err := c.Handle(context.Background(), Request{Amount: 5_000})
	want := Response{Route: "wire", Charge: 5_000}
	if err != nil || !ok || got != want {
		t.Errorf("Handle(5000) = %+v, %v, %v, want %+v, true, nil", got, ok, err, want)
	}
}

func TestUnclaimed(t *testing.T) {
	c := New(LimitHandler{Route: "cash", Max: 100})

	got, ok, err := c.Handle(context.Background(), Request{Amount: 1_000_000})
	if err != nil || ok || got != (Response{}) {
		t.Errorf("Handle(1e6) = %+v, %v, %v, want zero Response, false, nil", got, ok, err)
	}
}

func TestEmptyChain(t *testing.T) {
	c := New()

	got, ok, err := c.Handle(context.Background(), Request{Amount: 1})
	if err != nil || ok || got != (Response{}) {
		t.Errorf("Handle on an empty chain = %+v, %v, %v, want zero Response, false, nil", got, ok, err)
	}
	if c.Len() != 0 {
		t.Errorf("Len() = %d, want 0", c.Len())
	}
}

func TestNilHandlersAreSkipped(t *testing.T) {
	c := New(nil, LimitHandler{Route: "cash", Max: 100}, nil)

	got, ok, err := c.Handle(context.Background(), Request{Amount: 10})
	want := Response{Route: "cash", Charge: 10}
	if err != nil || !ok || got != want {
		t.Errorf("Handle = %+v, %v, %v, want %+v, true, nil", got, ok, err, want)
	}
}

func TestHandlerErrorEndsTheWalk(t *testing.T) {
	boom := errors.New("rail unavailable")
	var after atomic.Int32

	c := New(
		HandlerFunc(func(context.Context, Request) (Response, bool, error) {
			return Response{}, false, boom
		}),
		HandlerFunc(func(context.Context, Request) (Response, bool, error) {
			after.Add(1)
			return Response{Route: "wire"}, true, nil
		}),
	)

	_, ok, err := c.Handle(context.Background(), Request{Amount: 1})
	if ok || !errors.Is(err, boom) {
		t.Errorf("Handle = %v, %v, want false, %v", ok, err, boom)
	}
	if after.Load() != 0 {
		t.Error("a handler behind the failing one ran; an error must end the walk")
	}
}

func TestAlreadyCancelledContextRunsNoHandler(t *testing.T) {
	var entered atomic.Int32

	c := New(
		HandlerFunc(func(context.Context, Request) (Response, bool, error) {
			entered.Add(1)
			return Response{}, false, nil
		}),
		LimitHandler{Route: "cash", Max: 100},
	)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, ok, err := c.Handle(ctx, Request{Amount: 10})
	if ok || got != (Response{}) || !errors.Is(err, context.Canceled) {
		t.Errorf("Handle(cancelled) = %+v, %v, %v, want zero Response, false, context.Canceled", got, ok, err)
	}
	if entered.Load() != 0 {
		t.Errorf("%d handlers ran under an already-cancelled context, want 0", entered.Load())
	}
}

// slowDecliner is a legacy handler: it ignores the context and always takes d.
func slowDecliner(entered *atomic.Int32, d time.Duration) Handler {
	return HandlerFunc(func(context.Context, Request) (Response, bool, error) {
		entered.Add(1)
		time.Sleep(d)
		return Response{}, false, nil
	})
}

// TestCancelDuringTheWalkStopsTheChain is the graded test: the caller gives up
// while the second handler is running, and the chain must abandon the walk
// instead of paying for the remaining handlers.
func TestCancelDuringTheWalkStopsTheChain(t *testing.T) {
	const (
		handlers    = 8
		perHandler  = 60 * time.Millisecond
		cancelAfter = 90 * time.Millisecond
		// Correct: the running handler finishes (~120ms) and the walk stops.
		// Buggy: all 8 handlers run, ~480ms.
		ceiling = 260 * time.Millisecond
	)

	var entered atomic.Int32
	hs := make([]Handler, handlers)
	for i := range hs {
		hs[i] = slowDecliner(&entered, perHandler)
	}
	c := New(hs...)

	ctx, cancel := context.WithTimeout(context.Background(), cancelAfter)
	defer cancel()

	start := time.Now()
	got, ok, err := c.Handle(ctx, Request{Amount: 10})
	elapsed := time.Since(start)

	if ok || got != (Response{}) {
		t.Errorf("Handle = %+v, %v, want zero Response, false", got, ok)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("err = %v, want context.DeadlineExceeded: an abandoned walk must report why it stopped", err)
	}
	if elapsed > ceiling {
		t.Errorf("Handle took %v after the caller gave up at %v, want under %v: %d of %d handlers ran — the chain must re-check the context before entering each handler",
			elapsed, cancelAfter, ceiling, entered.Load(), handlers)
	}
}

func TestCancellationDoesNotPreemptAClaim(t *testing.T) {
	// The first handler claims before the deadline can fire; a claimed request
	// is answered, not cancelled.
	c := New(LimitHandler{Route: "cash", Max: 100})

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	got, ok, err := c.Handle(ctx, Request{Amount: 10})
	want := Response{Route: "cash", Charge: 10}
	if err != nil || !ok || got != want {
		t.Errorf("Handle = %+v, %v, %v, want %+v, true, nil", got, ok, err, want)
	}
}

func TestLiveContextRunsTheWholeChain(t *testing.T) {
	var entered atomic.Int32
	hs := make([]Handler, 5)
	for i := range hs {
		hs[i] = slowDecliner(&entered, time.Millisecond)
	}
	c := New(hs...)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	got, ok, err := c.Handle(ctx, Request{Amount: 1})
	if err != nil || ok || got != (Response{}) {
		t.Errorf("Handle = %+v, %v, %v, want zero Response, false, nil", got, ok, err)
	}
	if entered.Load() != 5 {
		t.Errorf("%d handlers ran, want 5: a live context must not cut the walk short", entered.Load())
	}
}
