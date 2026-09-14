package batchflushlostbug

import (
	"reflect"
	"testing"
)

func TestClosePartialBatch(t *testing.T) {
	s := &Sink{}
	b := NewBatcher(s, 3)
	for _, r := range []string{"a", "b", "c", "d"} {
		b.Add(r)
	}
	b.Close()
	want := [][]string{{"a", "b", "c"}, {"d"}}
	if !reflect.DeepEqual(s.Batches, want) {
		t.Errorf("Batches = %v, want %v — the partial batch must still reach the sink", s.Batches, want)
	}
}

func TestCloseExactMultiple(t *testing.T) {
	s := &Sink{}
	b := NewBatcher(s, 2)
	for _, r := range []string{"a", "b"} {
		b.Add(r)
	}
	b.Close()
	want := [][]string{{"a", "b"}}
	if !reflect.DeepEqual(s.Batches, want) {
		t.Errorf("Batches = %v, want %v — no empty batch on a clean boundary", s.Batches, want)
	}
}

func TestCloseWithNothingAdded(t *testing.T) {
	s := &Sink{}
	NewBatcher(s, 4).Close()
	if len(s.Batches) != 0 {
		t.Errorf("Batches = %v, want none", s.Batches)
	}
}

func TestCloseIsIdempotent(t *testing.T) {
	s := &Sink{}
	b := NewBatcher(s, 5)
	b.Add("a")
	b.Close()
	b.Close()
	want := [][]string{{"a"}}
	if !reflect.DeepEqual(s.Batches, want) {
		t.Errorf("Batches = %v, want %v", s.Batches, want)
	}
}

func TestCloseSingleRecordBatches(t *testing.T) {
	s := &Sink{}
	b := NewBatcher(s, 1)
	b.Add("a")
	b.Add("b")
	b.Close()
	want := [][]string{{"a"}, {"b"}}
	if !reflect.DeepEqual(s.Batches, want) {
		t.Errorf("Batches = %v, want %v", s.Batches, want)
	}
}
