package builderptrreceiverbug

import (
	"slices"
	"testing"
)

func TestDefaults(t *testing.T) {
	got := NewBuilder("/x").Build()
	if got.Method != "GET" || got.URL != "/x" || got.Body != "" {
		t.Errorf("Build() = %+v, want GET /x with no body", got)
	}
}

func TestChainedBody(t *testing.T) {
	got := NewBuilder("/x").Method("post").Body("hi").Build()
	if got.Method != "POST" || got.Body != "hi" {
		t.Errorf("Build() = %+v, want POST with body \"hi\"", got)
	}
}

func TestBodyOnStoredBuilder(t *testing.T) {
	b := NewBuilder("/x")
	b.Body("hi")

	if got := b.Build(); got.Body != "hi" {
		t.Errorf("Body = %q, want \"hi\": the setter must mutate the builder it was called on", got.Body)
	}
}

func TestCallsAcrossStatements(t *testing.T) {
	b := NewBuilder("/x")
	b.Header("A", "1")
	b.Body("payload")
	b.Header("B", "2")
	b.Method("put")

	got := b.Build()
	if got.Body != "payload" {
		t.Errorf("Body = %q, want \"payload\"", got.Body)
	}
	if got.Method != "PUT" {
		t.Errorf("Method = %q, want \"PUT\"", got.Method)
	}
	if !slices.Equal(got.Headers, []string{"A: 1", "B: 2"}) {
		t.Errorf("Headers = %v, want [A: 1 B: 2]", got.Headers)
	}
}

func TestSetterReturnsTheSameBuilder(t *testing.T) {
	b := NewBuilder("/x")
	if got := b.Body("hi"); got != b {
		t.Error("Body returned a different builder; every setter must return its receiver")
	}
}

func TestLastBodyWins(t *testing.T) {
	b := NewBuilder("/x")
	b.Body("first")
	b.Body("second")
	if got := b.Build(); got.Body != "second" {
		t.Errorf("Body = %q, want \"second\"", got.Body)
	}
}

func TestHeadersNotSharedAfterBody(t *testing.T) {
	b := NewBuilder("/x")
	b.Header("A", "1")
	c := b.Body("hi")
	c.Header("B", "2")

	if got := b.Build(); !slices.Equal(got.Headers, []string{"A: 1", "B: 2"}) {
		t.Errorf("Headers = %v, want [A: 1 B: 2]", got.Headers)
	}
}

func TestQuery(t *testing.T) {
	got := NewBuilder("/x").Query("a=1").Query("b=2").Build()
	if got.URL != "/x?a=1&b=2" {
		t.Errorf("URL = %q, want \"/x?a=1&b=2\"", got.URL)
	}
}

func TestBuildOwnsItsHeaders(t *testing.T) {
	b := NewBuilder("/x")
	b.Header("A", "1")
	r := b.Build()
	b.Header("B", "2")
	if !slices.Equal(r.Headers, []string{"A: 1"}) {
		t.Errorf("Headers = %v, want [A: 1]", r.Headers)
	}
}
