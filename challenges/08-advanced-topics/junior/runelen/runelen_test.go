package runelen

import (
	"testing"
	"unicode/utf8"
)

var samples = []string{"", "g", "go", "héllo", "日本語", "a日b", "🚀🚀", "naïve café"}

func TestMeasureMatchesStandardLibrary(t *testing.T) {
	for _, s := range samples {
		bytes, runes, sliceLen := Measure(s)
		if bytes != len(s) {
			t.Errorf("Measure(%q) bytes = %d, want %d", s, bytes, len(s))
		}
		if want := utf8.RuneCountInString(s); runes != want {
			t.Errorf("Measure(%q) runes = %d, want %d", s, runes, want)
		}
		if want := len([]rune(s)); sliceLen != want {
			t.Errorf("Measure(%q) sliceLen = %d, want %d", s, sliceLen, want)
		}
	}
}

func TestMeasureEmpty(t *testing.T) {
	bytes, runes, sliceLen := Measure("")
	if bytes != 0 || runes != 0 || sliceLen != 0 {
		t.Errorf("Measure(\"\") = (%d, %d, %d), want (0, 0, 0)", bytes, runes, sliceLen)
	}
}

func TestMeasureSingleASCIIRune(t *testing.T) {
	bytes, runes, sliceLen := Measure("g")
	if bytes != 1 || runes != 1 || sliceLen != 1 {
		t.Errorf("Measure(\"g\") = (%d, %d, %d), want (1, 1, 1)", bytes, runes, sliceLen)
	}
}

func TestMeasureMultiByteRune(t *testing.T) {
	bytes, runes, sliceLen := Measure("日本語")
	if bytes != 9 || runes != 3 || sliceLen != 3 {
		t.Errorf("Measure(\"日本語\") = (%d, %d, %d), want (9, 3, 3)", bytes, runes, sliceLen)
	}
}

func TestMeasureRuneCountsAgreeAndDoNotExceedBytes(t *testing.T) {
	for _, s := range samples {
		bytes, runes, sliceLen := Measure(s)
		if runes != sliceLen {
			t.Errorf("Measure(%q): runes = %d but sliceLen = %d", s, runes, sliceLen)
		}
		if runes > bytes {
			t.Errorf("Measure(%q): runes = %d exceeds bytes = %d", s, runes, bytes)
		}
	}
}
