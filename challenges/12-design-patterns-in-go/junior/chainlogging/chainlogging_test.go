package chainlogging

import (
	"slices"
	"testing"
)

func base(reply string) Handler {
	return HandlerFunc(func(string) string { return reply })
}

func TestWrapLogsAroundNext(t *testing.T) {
	var log Log
	h := Wrap("a", &log, base("ok"))

	if got := h.Handle("req"); got != "ok" {
		t.Errorf("Handle = %q, want \"ok\": the wrapper must return next's reply", got)
	}
	want := []string{"a in", "a out"}
	if !slices.Equal(log.Entries, want) {
		t.Errorf("entries = %v, want %v", log.Entries, want)
	}
}

func TestWrapPassesTheRequestThrough(t *testing.T) {
	var log Log
	var seen string
	h := Wrap("a", &log, HandlerFunc(func(req string) string {
		seen = req
		return "ok"
	}))

	h.Handle("payload")
	if seen != "payload" {
		t.Errorf("inner handler saw %q, want \"payload\"", seen)
	}
}

func TestChainOrderIsOutermostFirst(t *testing.T) {
	var log Log
	h := Chain(base("ok"), &log, "a", "b", "c")

	if got := h.Handle("req"); got != "ok" {
		t.Errorf("Handle = %q, want \"ok\"", got)
	}
	want := []string{"a in", "b in", "c in", "c out", "b out", "a out"}
	if !slices.Equal(log.Entries, want) {
		t.Errorf("entries = %v, want %v: names[0] must be the outermost layer", log.Entries, want)
	}
}

func TestChainNoNames(t *testing.T) {
	var log Log
	h := Chain(base("ok"), &log)

	if got := h.Handle("req"); got != "ok" {
		t.Errorf("Handle = %q, want \"ok\"", got)
	}
	if len(log.Entries) != 0 {
		t.Errorf("entries = %v, want none", log.Entries)
	}
}

func TestChainDoesNotHandleAtBuildTime(t *testing.T) {
	var log Log
	calls := 0
	Chain(HandlerFunc(func(string) string {
		calls++
		return "ok"
	}), &log, "a", "b")

	if calls != 0 || len(log.Entries) != 0 {
		t.Errorf("building the chain ran it: calls = %d, entries = %v", calls, log.Entries)
	}
}

func TestChainIsReusable(t *testing.T) {
	var log Log
	h := Chain(base("ok"), &log, "a")

	h.Handle("one")
	h.Handle("two")

	want := []string{"a in", "a out", "a in", "a out"}
	if !slices.Equal(log.Entries, want) {
		t.Errorf("entries = %v, want %v: a chain must survive more than one request", log.Entries, want)
	}
}

func TestChainInnermostSeesTheRequest(t *testing.T) {
	var log Log
	var seen string
	h := Chain(HandlerFunc(func(req string) string {
		seen = req
		return "reply:" + req
	}), &log, "outer", "inner")

	if got := h.Handle("req"); got != "reply:req" {
		t.Errorf("Handle = %q, want \"reply:req\"", got)
	}
	if seen != "req" {
		t.Errorf("innermost handler saw %q, want \"req\"", seen)
	}
}
