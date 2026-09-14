package setcheck

import "testing"

type target struct {
	N      int
	Other  string
	hidden int
}

func TestSetIntWritesExportedField(t *testing.T) {
	var v target
	if !SetInt(&v, "N", 7) {
		t.Fatal("SetInt = false, want true")
	}
	if v.N != 7 {
		t.Errorf("N = %d, want 7", v.N)
	}
}

func TestSetIntRefusesUnexportedField(t *testing.T) {
	var v target
	if SetInt(&v, "hidden", 7) {
		t.Errorf("SetInt = true for an unexported field, want false")
	}
	if v.hidden != 0 {
		t.Errorf("hidden = %d, want 0", v.hidden)
	}
}

func TestSetIntRefusesMissingField(t *testing.T) {
	var v target
	if SetInt(&v, "missing", 7) {
		t.Errorf("SetInt = true for a missing field, want false")
	}
}

func TestSetIntRefusesWrongKind(t *testing.T) {
	var v target
	if SetInt(&v, "Other", 7) {
		t.Errorf("SetInt = true for a string field, want false")
	}
	if v.Other != "" {
		t.Errorf("Other = %q, want empty", v.Other)
	}
}

func TestSetIntRefusesNonPointerAndNil(t *testing.T) {
	if SetInt(target{}, "N", 7) {
		t.Errorf("SetInt = true for a non-pointer, want false")
	}
	if SetInt((*target)(nil), "N", 7) {
		t.Errorf("SetInt = true for a nil pointer, want false")
	}
	if SetInt(nil, "N", 7) {
		t.Errorf("SetInt = true for nil, want false")
	}
}

func TestSetIntOverwrites(t *testing.T) {
	v := target{N: 1}
	if !SetInt(&v, "N", -5) {
		t.Fatal("SetInt = false, want true")
	}
	if v.N != -5 {
		t.Errorf("N = %d, want -5", v.N)
	}
}
