package ringoverwritebug

import (
	"reflect"
	"testing"
)

func TestSnapshotAfterWrap(t *testing.T) {
	r := NewRing(3)
	for _, v := range []int64{1, 2, 3, 4} {
		r.Add(v)
	}
	want := []int64{2, 3, 4}
	if got := r.Snapshot(); !reflect.DeepEqual(got, want) {
		t.Errorf("Snapshot = %v, want %v — oldest first, starting where the writes wrapped", got, want)
	}
}

func TestSnapshotNotYetFull(t *testing.T) {
	r := NewRing(3)
	r.Add(1)
	r.Add(2)
	if got := r.Snapshot(); !reflect.DeepEqual(got, []int64{1, 2}) {
		t.Errorf("Snapshot = %v, want [1 2]", got)
	}
}

func TestSnapshotExactlyFull(t *testing.T) {
	r := NewRing(3)
	for _, v := range []int64{1, 2, 3} {
		r.Add(v)
	}
	if got := r.Snapshot(); !reflect.DeepEqual(got, []int64{1, 2, 3}) {
		t.Errorf("Snapshot = %v, want [1 2 3]", got)
	}
}

func TestSnapshotManyWraps(t *testing.T) {
	r := NewRing(2)
	for v := int64(1); v <= 7; v++ {
		r.Add(v)
	}
	if got := r.Snapshot(); !reflect.DeepEqual(got, []int64{6, 7}) {
		t.Errorf("Snapshot = %v, want [6 7]", got)
	}
}

func TestSnapshotIsACopy(t *testing.T) {
	r := NewRing(2)
	r.Add(1)
	r.Add(2)
	snap := r.Snapshot()
	r.Add(3)
	if !reflect.DeepEqual(snap, []int64{1, 2}) {
		t.Errorf("snapshot changed after Add: %v", snap)
	}
}

func TestSnapshotEmpty(t *testing.T) {
	if got := NewRing(0).Snapshot(); got == nil || len(got) != 0 {
		t.Errorf("Snapshot = %v, want empty non-nil slice", got)
	}
}
