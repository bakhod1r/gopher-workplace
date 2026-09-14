package diffbaselinealiasbug

import "testing"

func equalProfiles(a, b Profile) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

func TestSingleDiff(t *testing.T) {
	got := Diff(Profile{"a": 10, "gone": 4}, Profile{"a": 15, "new": 7})
	want := Profile{"a": 5, "gone": -4, "new": 7}
	if !equalProfiles(got, want) {
		t.Errorf("Diff = %v, want %v", got, want)
	}
}

func TestBaselineIsNotMutated(t *testing.T) {
	baseline := Profile{"a": 10, "b": 20}
	Diff(baseline, Profile{"a": 15, "b": 20})
	want := Profile{"a": 10, "b": 20}
	if !equalProfiles(baseline, want) {
		t.Errorf("baseline after Diff = %v, want %v unchanged — Diff wrote into the profile it was handed", baseline, want)
	}
}

func TestDiffTwiceAgainstSameBaseline(t *testing.T) {
	baseline := Profile{"parse": 100, "encode": 50}
	first := Diff(baseline, Profile{"parse": 130, "encode": 50})
	firstCopy := Profile{}
	for k, v := range first {
		firstCopy[k] = v
	}
	second := Diff(baseline, Profile{"parse": 130, "encode": 50})
	if !equalProfiles(second, firstCopy) {
		t.Errorf("second Diff = %v, want %v — diffing the same pair twice must be identical", second, firstCopy)
	}
}

func TestRegressionsAcrossTwoCandidates(t *testing.T) {
	baseline := Profile{"parse": 100, "encode": 100}
	a := Regressions(baseline, Profile{"parse": 200, "encode": 100}, 50)
	b := Regressions(baseline, Profile{"parse": 100, "encode": 300}, 50)
	if len(a) != 1 || a[0] != "parse" {
		t.Errorf("Regressions(candidate A) = %v, want [parse]", a)
	}
	if len(b) != 1 || b[0] != "encode" {
		t.Errorf("Regressions(candidate B) = %v, want [encode] — the baseline was corrupted by the first comparison", b)
	}
}

func TestBaselineSurvivesManyDiffsAtScale(t *testing.T) {
	const n = 50000
	baseline := make(Profile, n)
	current := make(Profile, n)
	for i := 0; i < n; i++ {
		k := string(rune('a'+i%26)) + string(rune('a'+(i/26)%26)) + string(rune('a'+(i/676)%26)) + string(rune('a'+(i/17576)%26))
		baseline[k] = int64(i)
		current[k] = int64(i) + 1
	}
	before := make(Profile, len(baseline))
	for k, v := range baseline {
		before[k] = v
	}
	for round := 0; round < 3; round++ {
		if got := TotalDelta(baseline, current); got != int64(len(current)) {
			t.Fatalf("round %d: TotalDelta = %d, want %d — the baseline drifted between rounds", round, got, len(current))
		}
	}
	if !equalProfiles(baseline, before) {
		t.Errorf("baseline changed after 3 diffs at n=%d — Diff aliased the caller's map", n)
	}
}

func TestEmptyProfiles(t *testing.T) {
	if len(Diff(Profile{}, Profile{})) != 0 {
		t.Errorf("Diff of two empty profiles is not empty")
	}
}
