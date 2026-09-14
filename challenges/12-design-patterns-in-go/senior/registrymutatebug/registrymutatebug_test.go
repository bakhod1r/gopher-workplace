package registrymutatebug

import (
	"errors"
	"slices"
	"testing"
)

func filled(t *testing.T) *Registry {
	t.Helper()
	r := New()
	for _, b := range []Backend{
		{Name: "us", Region: "us-east", Weight: 10, Enabled: true},
		{Name: "eu", Region: "eu-west", Weight: 20, Enabled: true},
		{Name: "ap", Region: "ap-south", Weight: 30, Enabled: false},
	} {
		if err := r.Register(b); err != nil {
			t.Fatalf("Register(%s) err = %v", b.Name, err)
		}
	}
	return r
}

func TestRegisterAndLookup(t *testing.T) {
	r := filled(t)

	b, ok := r.Lookup("us")
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if b.Region != "us-east" || b.Weight != 10 {
		t.Errorf("backend = %+v, want us-east/10", b)
	}
}

func TestRegisterRejectsDuplicate(t *testing.T) {
	r := filled(t)

	if err := r.Register(Backend{Name: "us"}); !errors.Is(err, ErrDuplicate) {
		t.Errorf("err = %v, want ErrDuplicate", err)
	}
}

func TestNames(t *testing.T) {
	if got := filled(t).Names(); !slices.Equal(got, []string{"ap", "eu", "us"}) {
		t.Errorf("Names = %v, want [ap eu us]", got)
	}
}

func TestSnapshotHasEverything(t *testing.T) {
	snap := filled(t).Snapshot()

	if len(snap) != 3 {
		t.Fatalf("len(snapshot) = %d, want 3", len(snap))
	}
	if snap["eu"].Weight != 20 {
		t.Errorf("eu weight = %d, want 20", snap["eu"].Weight)
	}
}

func TestSnapshotReflectsLaterState(t *testing.T) {
	r := filled(t)
	r.SetEnabled("ap", true)

	if !r.Snapshot()["ap"].Enabled {
		t.Error("snapshot did not reflect a change made before it was taken")
	}
}

func TestDeletingFromASnapshotDoesNotAffectTheRegistry(t *testing.T) {
	r := filled(t)
	snap := r.Snapshot()

	delete(snap, "eu")

	if r.Len() != 3 {
		t.Errorf("Len = %d, want 3", r.Len())
	}
	if _, ok := r.Lookup("eu"); !ok {
		t.Error("eu disappeared from the registry")
	}
}

func TestMutatingASnapshotEntryDoesNotAffectTheRegistry(t *testing.T) {
	r := filled(t)
	snap := r.Snapshot()

	snap["us"].Weight = 99

	b, _ := r.Lookup("us")
	if b.Weight != 10 {
		t.Errorf("registered weight = %d, want 10: a snapshot must not alias the registry", b.Weight)
	}
}

func TestWhatIfCalculationOnASnapshot(t *testing.T) {
	r := filled(t)
	snap := r.Snapshot()

	// A caller asks "what would the enabled set look like if ap were on?"
	snap["ap"].Enabled = true
	total := 0
	for _, b := range snap {
		if b.Enabled {
			total += b.Weight
		}
	}
	if total != 60 {
		t.Fatalf("what-if total = %d, want 60", total)
	}

	if got := r.Enabled(); !slices.Equal(got, []string{"eu", "us"}) {
		t.Errorf("Enabled = %v, want [eu us]: the what-if must not have been applied", got)
	}
}

func TestSnapshotsAreIndependentOfEachOther(t *testing.T) {
	r := filled(t)

	first := r.Snapshot()
	second := r.Snapshot()
	first["us"].Region = "moon"

	if second["us"].Region != "us-east" {
		t.Errorf("second snapshot region = %q, want us-east: snapshots must not share state", second["us"].Region)
	}
}

func TestRegistryStillWritableThroughItsAPI(t *testing.T) {
	r := filled(t)

	if !r.SetEnabled("ap", true) {
		t.Fatal("SetEnabled = false, want true")
	}

	if got := r.Enabled(); !slices.Equal(got, []string{"ap", "eu", "us"}) {
		t.Errorf("Enabled = %v, want [ap eu us]", got)
	}
}

func TestSetEnabledUnknownName(t *testing.T) {
	if filled(t).SetEnabled("nope", true) {
		t.Error("SetEnabled on an unknown name = true, want false")
	}
}

func TestEnabled(t *testing.T) {
	if got := filled(t).Enabled(); !slices.Equal(got, []string{"eu", "us"}) {
		t.Errorf("Enabled = %v, want [eu us]", got)
	}
}

func TestSnapshotOfEmptyRegistry(t *testing.T) {
	snap := New().Snapshot()

	if snap == nil {
		t.Error("Snapshot = nil, want an empty map")
	}
	if len(snap) != 0 {
		t.Errorf("len = %d, want 0", len(snap))
	}
}

func TestSnapshotAfterRegistrySeesNewEntries(t *testing.T) {
	r := filled(t)
	before := r.Snapshot()

	if err := r.Register(Backend{Name: "sa", Weight: 5, Enabled: true}); err != nil {
		t.Fatalf("Register err = %v", err)
	}

	if _, ok := before["sa"]; ok {
		t.Error("an older snapshot grew a new entry")
	}
	if _, ok := r.Snapshot()["sa"]; !ok {
		t.Error("a new snapshot is missing the new entry")
	}
}
