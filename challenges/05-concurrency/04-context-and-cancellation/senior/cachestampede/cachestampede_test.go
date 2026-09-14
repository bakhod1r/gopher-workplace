package cachestampede

import (
	"context"
	"errors"
	"testing"
)

var errOriginDown = errors.New("origin unavailable")

// requestIDKey is the key an unrelated tracing middleware uses on the same
// context. It is an ordinary string, exactly like a careless key of our own.
var requestIDKey = "fill_key"

func loader(value string, err error, seen *string, calls *int) Load {
	return func(ctx context.Context, key string) (string, error) {
		*calls++
		if inflight, ok := FillInFlight(ctx); ok {
			*seen = inflight
		}
		return value, err
	}
}

// nesting models a loader that calls back into the cache for the same key.
func nesting(inner *error, calls *int) Load {
	return func(ctx context.Context, key string) (string, error) {
		*calls++
		_, err := Fill(ctx, key, loader("inner", nil, new(string), new(int)))
		*inner = err
		return "outer", nil
	}
}

func plainCtx() context.Context { return context.Background() }

// tracedCtx carries another package's value stored under a plain string key.
func tracedCtx() context.Context {
	return context.WithValue(context.Background(), requestIDKey, "req-7f3a")
}

func TestFill(t *testing.T) {
	cases := []struct {
		name       string
		ctx        context.Context
		load       Load
		want       string
		wantErr    error
		wantCalls  int
		wantInFlig string
	}{
		{"cold_key", plainCtx(), loader("eur-1.09", nil, new(string), new(int)), "eur-1.09", nil, 1, ""},
		{"origin_down", plainCtx(), loader("", errOriginDown, new(string), new(int)), "", errOriginDown, 1, ""},
		{"foreign_middleware_value", tracedCtx(), loader("eur-1.09", nil, new(string), new(int)), "eur-1.09", nil, 1, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			seen := ""
			got, err := Fill(tc.ctx, "prices:eu", loader(tc.want, tc.wantErr, &seen, &calls))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Fill() error = %v, want %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("Fill() = %q, want %q", got, tc.want)
			}
			if calls != tc.wantCalls {
				t.Errorf("loader called %d times, want %d", calls, tc.wantCalls)
			}
			if seen != "prices:eu" {
				t.Errorf("loader saw in-flight key %q, want %q", seen, "prices:eu")
			}
		})
	}
}

func TestFillInFlight(t *testing.T) {
	t.Run("no_marker", func(t *testing.T) {
		if key, ok := FillInFlight(context.Background()); ok {
			t.Errorf("FillInFlight() = %q, true; want \"\", false", key)
		}
	})

	t.Run("foreign_value_is_not_a_marker", func(t *testing.T) {
		if key, ok := FillInFlight(tracedCtx()); ok {
			t.Errorf("FillInFlight() = %q, true on a context carrying only another package's value; want \"\", false", key)
		}
	})

	t.Run("own_marker_is_found", func(t *testing.T) {
		ctx := WithFill(tracedCtx(), "prices:eu")
		key, ok := FillInFlight(ctx)
		if !ok || key != "prices:eu" {
			t.Errorf("FillInFlight() = %q, %v; want %q, true", key, ok, "prices:eu")
		}
	})

	t.Run("nested_fill_is_refused", func(t *testing.T) {
		var inner error
		calls := 0
		got, err := Fill(context.Background(), "prices:eu", nesting(&inner, &calls))
		if err != nil {
			t.Fatalf("Fill() error = %v, want nil", err)
		}
		if got != "outer" {
			t.Errorf("Fill() = %q, want %q", got, "outer")
		}
		if !errors.Is(inner, ErrAlreadyFilling) {
			t.Errorf("nested Fill() error = %v, want %v", inner, ErrAlreadyFilling)
		}
	})
}
