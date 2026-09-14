package labelsumkeybug

import (
	"reflect"
	"testing"
)

func TestSumByLabel(t *testing.T) {
	got := SumByLabel([]Sample{
		{map[string]string{"kind": "read"}, 3},
		{map[string]string{"kind": "write"}, 4},
		{map[string]string{"kind": "read"}, 2},
	}, "kind")
	want := map[string]int64{"read": 5, "write": 4}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SumByLabel = %v, want %v", got, want)
	}
}

func TestUnlabelledWorkIsItsOwnGroup(t *testing.T) {
	got := SumByLabel([]Sample{
		{map[string]string{"kind": "read"}, 3},
		{map[string]string{"tenant": "acme"}, 4},
		{nil, 1},
	}, "kind")
	want := map[string]int64{"read": 3, "": 5}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SumByLabel = %v, want %v — samples without the key are not noise", got, want)
	}
}

func TestGroupsAccountForTheWholeProfile(t *testing.T) {
	samples := []Sample{
		{map[string]string{"kind": "read"}, 10},
		{nil, 90},
	}
	var profileTotal int64
	for _, s := range samples {
		profileTotal += s.Value
	}
	if got := Total(SumByLabel(samples, "kind")); got != profileTotal {
		t.Errorf("groups total %d, profile total %d — grouping must not lose samples", got, profileTotal)
	}
}

func TestOtherKeysAreIgnored(t *testing.T) {
	got := SumByLabel([]Sample{
		{map[string]string{"kind": "read", "tenant": "acme"}, 3},
	}, "tenant")
	want := map[string]int64{"acme": 3}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SumByLabel = %v, want %v", got, want)
	}
}

func TestSkipsNonPositiveValues(t *testing.T) {
	got := SumByLabel([]Sample{
		{map[string]string{"kind": "read"}, 0},
		{nil, -2},
	}, "kind")
	if got == nil || len(got) != 0 {
		t.Errorf("SumByLabel = %v, want empty non-nil map", got)
	}
}
