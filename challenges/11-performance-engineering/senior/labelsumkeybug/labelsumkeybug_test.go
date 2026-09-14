package labelsumkeybug

import (
	"reflect"
	"testing"
)

func TestSumByLabelsSingleLabel(t *testing.T) {
	got := SumByLabels([]Sample{
		{map[string]string{"region": "eu"}, 2},
		{map[string]string{"region": "eu"}, 3},
		{map[string]string{"region": "us"}, 1},
	}, []string{"region"})
	want := []Group{{"eu", 5}, {"us", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SumByLabels = %v, want %v", got, want)
	}
}

func TestSumByLabelsSeparatesFields(t *testing.T) {
	got := SumByLabels([]Sample{
		{map[string]string{"a": "ab", "b": "c"}, 1},
		{map[string]string{"a": "a", "b": "bc"}, 2},
	}, []string{"a", "b"})
	want := []Group{{"a|bc", 2}, {"ab|c", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SumByLabels = %v, want %v — distinct label values must not run together", got, want)
	}
}

func TestSumByLabelsCombination(t *testing.T) {
	got := SumByLabels([]Sample{
		{map[string]string{"region": "eu", "tier": "free"}, 1},
		{map[string]string{"region": "eu", "tier": "paid"}, 4},
	}, []string{"region", "tier"})
	want := []Group{{"eu|paid", 4}, {"eu|free", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SumByLabels = %v, want %v", got, want)
	}
}

func TestSumByLabelsMissingLabel(t *testing.T) {
	got := SumByLabels([]Sample{
		{map[string]string{"region": "eu"}, 1},
		{nil, 2},
	}, []string{"region"})
	want := []Group{{"", 2}, {"eu", 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SumByLabels = %v, want %v", got, want)
	}
}

func TestSumByLabelsNoSamples(t *testing.T) {
	got := SumByLabels(nil, []string{"region"})
	if got == nil || len(got) != 0 {
		t.Errorf("SumByLabels = %v, want empty non-nil slice", got)
	}
}
