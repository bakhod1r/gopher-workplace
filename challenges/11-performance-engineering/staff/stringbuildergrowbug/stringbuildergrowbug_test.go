package stringbuildergrowbug

import (
	"strings"
	"testing"
)

func TestJoinIsCorrect(t *testing.T) {
	cases := []struct {
		fields []string
		want   string
	}{
		{nil, ""},
		{[]string{"solo"}, "solo"},
		{[]string{"a", "b", "c"}, "a|b|c"},
		{[]string{"", "", ""}, "||"},
	}
	for _, c := range cases {
		if got := Join(c.fields, '|'); got != c.want {
			t.Errorf("Join(%q) = %q, want %q", c.fields, got, c.want)
		}
	}
}

func TestEncodeUsesComma(t *testing.T) {
	if got, want := Encode(Record{Fields: []string{"x", "y"}}), "x,y"; got != want {
		t.Errorf("Encode = %q, want %q", got, want)
	}
}

func TestSizeOfMatchesJoin(t *testing.T) {
	fields := []string{"alpha", "beta", "", "gamma"}
	if got, want := SizeOf(fields), len(Join(fields, ',')); got != want {
		t.Errorf("SizeOf = %d, want %d — the reservation must be the exact output size", got, want)
	}
	if got := SizeOf(nil); got != 0 {
		t.Errorf("SizeOf(nil) = %d, want 0", got)
	}
}

// TestJoinAllocatesOnce is the staff dial: joining a record must cost exactly
// one allocation, the one the builder reserves up front.
func TestJoinAllocatesOnce(t *testing.T) {
	fields := make([]string, 512)
	for i := range fields {
		fields[i] = strings.Repeat("f", 12)
	}
	// Warm up so the measurement is of the steady state.
	for i := 0; i < 10; i++ {
		_ = Join(fields, ',')
	}
	avg := testing.AllocsPerRun(200, func() { _ = Join(fields, ',') })
	if avg > 1 {
		t.Errorf("AllocsPerRun = %v, want at most 1 — the builder is reserving the wrong size and regrowing while it writes", avg)
	}
}

func TestSmallJoinAllocatesOnce(t *testing.T) {
	fields := []string{"alpha", "beta", "gamma", "delta", "epsilon", "zeta", "eta", "theta"}
	for i := 0; i < 10; i++ {
		_ = Join(fields, ',')
	}
	avg := testing.AllocsPerRun(200, func() { _ = Join(fields, ',') })
	if avg > 1 {
		t.Errorf("AllocsPerRun = %v over 8 fields, want at most 1 — the reservation is being sized by the field count, not the byte count", avg)
	}
}

func TestJoinAtScaleIsCorrect(t *testing.T) {
	const n = 100000
	fields := make([]string, n)
	for i := range fields {
		fields[i] = "ab"
	}
	out := Join(fields, ',')
	if got, want := len(out), SizeOf(fields); got != want {
		t.Errorf("len(Join) = %d, want %d", got, want)
	}
	if !strings.HasPrefix(out, "ab,ab,") || !strings.HasSuffix(out, ",ab") {
		t.Errorf("Join produced malformed output at scale")
	}
}
