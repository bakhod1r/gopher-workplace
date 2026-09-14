package optdefaultorderbug

import (
	"testing"
	"time"
)

func want() Cache {
	return Cache{Name: "cache", MaxSize: 1024, TTL: time.Minute, Evict: true}
}

func TestNewDefaults(t *testing.T) {
	if got := New(); got != want() {
		t.Errorf("New() = %+v, want %+v", got, want())
	}
}

func TestOptionOverridesDefault(t *testing.T) {
	got := New(WithMaxSize(10))
	w := want()
	w.MaxSize = 10
	if got != w {
		t.Errorf("New(WithMaxSize(10)) = %+v, want %+v", got, w)
	}
}

func TestAllOptions(t *testing.T) {
	got := New(WithName("sessions"), WithMaxSize(64), WithTTL(2*time.Hour), WithoutEviction())
	w := Cache{Name: "sessions", MaxSize: 64, TTL: 2 * time.Hour, Evict: false}
	if got != w {
		t.Errorf("New(all) = %+v, want %+v", got, w)
	}
}

func TestExplicitZeroSurvives(t *testing.T) {
	got := New(WithMaxSize(0), WithTTL(0))
	w := want()
	w.MaxSize, w.TTL = 0, 0
	if got != w {
		t.Errorf("New(WithMaxSize(0), WithTTL(0)) = %+v, want %+v: an explicit zero is a choice, not an unset field", got, w)
	}
}

func TestBoolOptionSurvives(t *testing.T) {
	if got := New(WithoutEviction()); got.Evict {
		t.Error("Evict = true, want false: WithoutEviction must beat the default")
	}
}

func TestLastOptionWins(t *testing.T) {
	if got := New(WithMaxSize(1), WithMaxSize(2)); got.MaxSize != 2 {
		t.Errorf("MaxSize = %d, want 2", got.MaxSize)
	}
}

func TestCallsAreIndependent(t *testing.T) {
	_ = New(WithName("first"), WithMaxSize(1))
	if got := New(); got != want() {
		t.Errorf("New() = %+v, want %+v", got, want())
	}
}
