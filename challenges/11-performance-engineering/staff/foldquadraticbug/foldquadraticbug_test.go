package foldquadraticbug

import (
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestRenderSingleRow(t *testing.T) {
	if got := Render([]string{"a;b 3"}); got != "a;b 3\n" {
		t.Errorf("Render = %q, want \"a;b 3\\n\"", got)
	}
}

func TestRenderSeveralRows(t *testing.T) {
	got := Render([]string{"a 1", "b 2"})
	if got != "a 1\nb 2\n" {
		t.Errorf("Render = %q, want \"a 1\\nb 2\\n\"", got)
	}
}

func TestRenderTrimsRows(t *testing.T) {
	if got := Render([]string{"  a 1  "}); got != "a 1\n" {
		t.Errorf("Render = %q, want \"a 1\\n\"", got)
	}
}

func TestRenderEmpty(t *testing.T) {
	if got := Render(nil); got != "" {
		t.Errorf("Render = %q, want \"\"", got)
	}
}

func TestRenderScales(t *testing.T) {
	const n = 200000
	rows := make([]string, n)
	for i := range rows {
		rows[i] = "symbol" + strconv.Itoa(i) + " 1"
	}
	done := make(chan string, 1)
	go func() { done <- Render(rows) }()
	select {
	case got := <-done:
		if strings.Count(got, "\n") != n {
			t.Errorf("got %d lines, want %d", strings.Count(got, "\n"), n)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Render did not finish %d rows in 3s — the cost must be linear in the output size", n)
	}
}

func TestRenderAllocatesFewTimes(t *testing.T) {
	rows := make([]string, 1000)
	for i := range rows {
		rows[i] = "symbol" + strconv.Itoa(i) + " 1"
	}
	if got := testing.AllocsPerRun(10, func() { Render(rows) }); got > 30 {
		t.Errorf("AllocsPerRun = %v, want at most 30 — the report must not reallocate once per row", got)
	}
}
