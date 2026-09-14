package quadraticappendbug

import (
	"reflect"
	"strconv"
	"testing"
	"time"
)

func TestRecentReversesOrder(t *testing.T) {
	got := Recent([]string{"a", "b", "c"})
	want := []string{"c", "b", "a"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Recent = %v, want %v", got, want)
	}
}

func TestRecentSingleAndEmpty(t *testing.T) {
	if got := Recent([]string{"a"}); !reflect.DeepEqual(got, []string{"a"}) {
		t.Errorf("Recent = %v, want [a]", got)
	}
	if got := Recent(nil); got == nil || len(got) != 0 {
		t.Errorf("Recent = %v, want empty non-nil slice", got)
	}
}

func TestRecentKeepsDuplicates(t *testing.T) {
	got := Recent([]string{"a", "a", "b"})
	want := []string{"b", "a", "a"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Recent = %v, want %v", got, want)
	}
}

func TestRecentScales(t *testing.T) {
	const n = 200000
	names := make([]string, n)
	for i := range names {
		names[i] = strconv.Itoa(i)
	}
	done := make(chan []string, 1)
	go func() { done <- Recent(names) }()
	select {
	case got := <-done:
		if len(got) != n || got[0] != strconv.Itoa(n-1) || got[n-1] != "0" {
			t.Errorf("Recent produced the wrong result at scale")
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("Recent did not finish %d samples in 3s — the cost must be linear, not quadratic", n)
	}
}

func TestRecentAllocatesOnce(t *testing.T) {
	names := make([]string, 1000)
	for i := range names {
		names[i] = strconv.Itoa(i)
	}
	if got := testing.AllocsPerRun(20, func() { Recent(names) }); got > 1 {
		t.Errorf("AllocsPerRun = %v, want at most 1 — the output slice is already preallocated", got)
	}
}
