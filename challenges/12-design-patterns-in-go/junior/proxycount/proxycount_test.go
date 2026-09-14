package proxycount

import "testing"

func echo() Service {
	return ServiceFunc(func(k string) string { return "v:" + k })
}

func TestGetForwardsUnchanged(t *testing.T) {
	p := NewCountingProxy(echo())
	if got := p.Get("a"); got != "v:a" {
		t.Errorf("Get(\"a\") = %q, want %q", got, "v:a")
	}
	if got := p.Get(""); got != "v:" {
		t.Errorf("Get(\"\") = %q, want %q", got, "v:")
	}
}

func TestZeroCallsBeforeUse(t *testing.T) {
	p := NewCountingProxy(echo())
	if got := p.Calls(); got != 0 {
		t.Errorf("Calls() = %d before any call, want 0", got)
	}
	if got := p.CallsFor("a"); got != 0 {
		t.Errorf("CallsFor(\"a\") = %d before any call, want 0", got)
	}
}

func TestCallsCountsEveryCall(t *testing.T) {
	p := NewCountingProxy(echo())
	p.Get("a")
	p.Get("b")
	p.Get("a")
	if got := p.Calls(); got != 3 {
		t.Errorf("Calls() = %d, want 3", got)
	}
}

func TestCallsForIsPerKey(t *testing.T) {
	p := NewCountingProxy(echo())
	p.Get("a")
	p.Get("b")
	p.Get("a")
	if got := p.CallsFor("a"); got != 2 {
		t.Errorf("CallsFor(\"a\") = %d, want 2", got)
	}
	if got := p.CallsFor("b"); got != 1 {
		t.Errorf("CallsFor(\"b\") = %d, want 1", got)
	}
	if got := p.CallsFor("zz"); got != 0 {
		t.Errorf("CallsFor(\"zz\") = %d for an unrequested key, want 0", got)
	}
}

func TestEveryCallReachesTheSubject(t *testing.T) {
	reached := 0
	p := NewCountingProxy(ServiceFunc(func(k string) string {
		reached++
		return k
	}))
	for range 5 {
		p.Get("a")
	}
	if reached != 5 {
		t.Errorf("subject saw %d calls, want 5: the proxy must pass every call through, not answer any itself", reached)
	}
	if got := p.Calls(); got != 5 {
		t.Errorf("Calls() = %d, want 5", got)
	}
}

func TestProxiesAreIndependent(t *testing.T) {
	a := NewCountingProxy(echo())
	b := NewCountingProxy(echo())
	a.Get("x")
	a.Get("x")
	b.Get("x")
	if a.Calls() != 2 || b.Calls() != 1 {
		t.Errorf("Calls() = %d, %d, want 2, 1: each proxy owns its own counters", a.Calls(), b.Calls())
	}
	if a.CallsFor("x") != 2 || b.CallsFor("x") != 1 {
		t.Errorf("CallsFor(\"x\") = %d, %d, want 2, 1", a.CallsFor("x"), b.CallsFor("x"))
	}
}

func TestProxySatisfiesService(t *testing.T) {
	var s Service = NewCountingProxy(echo())
	if got := s.Get("k"); got != "v:k" {
		t.Errorf("through the Service interface, Get(\"k\") = %q, want %q", got, "v:k")
	}
}
