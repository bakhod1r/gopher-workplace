package stringbuildergrowbug

import (
	"strconv"
	"strings"
	"testing"
)

func TestJoinFrames(t *testing.T) {
	if got := Join([]string{"a", "b", "c"}); got != "a;b;c" {
		t.Errorf("Join = %q, want \"a;b;c\"", got)
	}
}

func TestJoinSingleFrame(t *testing.T) {
	if got := Join([]string{"main"}); got != "main" {
		t.Errorf("Join = %q, want \"main\"", got)
	}
}

func TestJoinEmpty(t *testing.T) {
	if got := Join(nil); got != "" {
		t.Errorf("Join = %q, want \"\"", got)
	}
}

func TestJoinDeepStack(t *testing.T) {
	frames := make([]string, 64)
	for i := range frames {
		frames[i] = "frame" + strconv.Itoa(i)
	}
	got := Join(frames)
	if strings.Count(got, ";") != 63 {
		t.Errorf("got %d separators, want 63", strings.Count(got, ";"))
	}
}

func TestJoinAllocatesOnce(t *testing.T) {
	frames := make([]string, 64)
	for i := range frames {
		frames[i] = "frame" + strconv.Itoa(i)
	}
	if got := testing.AllocsPerRun(50, func() { Join(frames) }); got > 1 {
		t.Errorf("AllocsPerRun = %v, want at most 1 — the buffer must be reserved before the loop, not grown during it", got)
	}
}
