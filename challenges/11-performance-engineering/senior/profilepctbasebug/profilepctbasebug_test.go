package profilepctbasebug

import (
	"reflect"
	"testing"
)

func TestReportPercentOfWholeProfile(t *testing.T) {
	got := Report([]Entry{{"a", 1}, {"b", 3}}, 1)
	if !reflect.DeepEqual(got, []string{"b 3 75.0%"}) {
		t.Errorf("Report = %v, want [b 3 75.0%%] — the share is of the whole profile", got)
	}
}

func TestReportTruncatedPercentsDoNotSumTo100(t *testing.T) {
	got := Report([]Entry{{"a", 5}, {"b", 3}, {"c", 2}}, 2)
	want := []string{"a 5 50.0%", "b 3 30.0%"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Report = %v, want %v — the hidden row still counts in the base", got, want)
	}
}

func TestReportAllRowsShown(t *testing.T) {
	got := Report([]Entry{{"a", 1}, {"b", 1}}, 5)
	want := []string{"a 1 50.0%", "b 1 50.0%"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Report = %v, want %v", got, want)
	}
}

func TestReportZeroTotal(t *testing.T) {
	got := Report([]Entry{{"a", 0}}, 1)
	if got == nil || len(got) != 0 {
		t.Errorf("Report = %v, want empty non-nil slice", got)
	}
}

func TestReportNoRows(t *testing.T) {
	got := Report([]Entry{{"a", 1}}, 0)
	if got == nil || len(got) != 0 {
		t.Errorf("Report = %v, want empty non-nil slice", got)
	}
}
