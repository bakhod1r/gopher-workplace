package initstampede

import (
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	cases := []struct {
		name    string
		callers int
		want    []string
	}{
		{"single_caller", 1, []string{"cfg"}},
		{"three_callers", 3, []string{"cfg", "cfg", "cfg"}},
		{"no_callers", 0, []string{}},
		{"negative_callers", -2, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := LoadConfig(tc.callers, func() string { return "cfg" })
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("LoadConfig(%d) = %v, want %v", tc.callers, got, tc.want)
			}
		})
	}
}

// TestLoadConfigLoadsOnce is the stampede. The injected load releases everyone
// as soon as a second caller is inside it, so a check-then-act guard is caught
// immediately rather than by luck; a correct one never gets a second caller in
// there and simply waits out the bound.
func TestLoadConfigLoadsOnce(t *testing.T) {
	const callers = 64

	gate := make(chan struct{})
	var once sync.Once
	var inside, calls atomic.Int64

	got := LoadConfig(callers, func() string {
		calls.Add(1)
		if inside.Add(1) > 1 {
			once.Do(func() { close(gate) })
		}

		select {
		case <-gate:
		case <-time.After(150 * time.Millisecond):
		}

		inside.Add(-1)
		return "cfg"
	})

	if len(got) != callers {
		t.Fatalf("got %d values, want %d", len(got), callers)
	}
	for i, v := range got {
		if v != "cfg" {
			t.Fatalf("caller %d got %q, want %q", i, v, "cfg")
		}
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("load called %d times, want exactly 1 — every caller stampeded the origin", n)
	}
}
