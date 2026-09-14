package builderdefaults

import (
	"testing"
	"time"
)

func allDefaults() Server {
	return Server{Addr: DefaultAddr, Timeout: DefaultTimeout, MaxConns: DefaultMaxConns, Verbose: DefaultVerbose}
}

func TestEmptyBuilderIsAllDefaults(t *testing.T) {
	if got := NewBuilder().Build(); got != allDefaults() {
		t.Errorf("Build() = %+v, want %+v", got, allDefaults())
	}
}

func TestZeroBuilderIsUsable(t *testing.T) {
	var b Builder
	if got := b.Build(); got != allDefaults() {
		t.Errorf("zero Builder.Build() = %+v, want %+v", got, allDefaults())
	}
}

func TestSetFieldWins(t *testing.T) {
	got := NewBuilder().MaxConns(10).Build()
	want := allDefaults()
	want.MaxConns = 10
	if got != want {
		t.Errorf("Build() = %+v, want %+v", got, want)
	}
}

func TestExplicitZeroSurvives(t *testing.T) {
	got := NewBuilder().MaxConns(0).Timeout(0).Verbose(false).Addr("").Build()
	want := Server{Addr: "", Timeout: 0, MaxConns: 0, Verbose: false}
	if got != want {
		t.Errorf("Build() = %+v, want %+v: an explicit zero is a choice, not an omission", got, want)
	}
}

func TestPartialSet(t *testing.T) {
	got := NewBuilder().Verbose(false).Build()
	want := allDefaults()
	want.Verbose = false
	if got != want {
		t.Errorf("Build() = %+v, want %+v", got, want)
	}
}

func TestLastCallWins(t *testing.T) {
	if got := NewBuilder().Timeout(time.Second).Timeout(2 * time.Second).Build(); got.Timeout != 2*time.Second {
		t.Errorf("Timeout = %v, want 2s", got.Timeout)
	}
}

func TestIsSet(t *testing.T) {
	b := NewBuilder().Timeout(0)
	if !b.IsSet("timeout") {
		t.Error("IsSet(\"timeout\") = false, want true after Timeout(0)")
	}
	for _, f := range []string{"addr", "maxconns", "verbose"} {
		if b.IsSet(f) {
			t.Errorf("IsSet(%q) = true, want false", f)
		}
	}
	if b.IsSet("nosuchfield") {
		t.Error("IsSet(\"nosuchfield\") = true, want false")
	}
}

func TestBuildIsRepeatable(t *testing.T) {
	b := NewBuilder().MaxConns(7)
	if first, second := b.Build(), b.Build(); first != second {
		t.Errorf("Build() twice = %+v then %+v, want the same server", first, second)
	}
}

func TestBuildersAreIndependent(t *testing.T) {
	a := NewBuilder().MaxConns(1)
	c := NewBuilder()
	if got := c.Build(); got != allDefaults() {
		t.Errorf("second builder = %+v, want %+v", got, allDefaults())
	}
	if got := a.Build(); got.MaxConns != 1 {
		t.Errorf("first builder MaxConns = %d, want 1", got.MaxConns)
	}
}
