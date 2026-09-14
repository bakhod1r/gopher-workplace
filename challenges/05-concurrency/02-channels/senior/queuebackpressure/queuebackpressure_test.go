package queuebackpressure

import (
	"reflect"
	"strconv"
	"testing"
)

func TestAdmitDocuments(t *testing.T) {
	cases := []struct {
		name       string
		docs       []string
		capacity   int
		wantQueued []string
		wantShed   []string
	}{
		{"burst_over_capacity", []string{"d1", "d2", "d3"}, 2, []string{"d1", "d2"}, []string{"d3"}},
		{"fits_easily", []string{"d1"}, 5, []string{"d1"}, nil},
		{"no_documents", nil, 2, nil, nil},
		{"capacity_one", []string{"d1", "d2"}, 1, []string{"d1"}, []string{"d2"}},
		{"capacity_zero_means_one", []string{"d1", "d2", "d3"}, 0, []string{"d1"}, []string{"d2", "d3"}},
		{"exact_fit", []string{"d1", "d2"}, 2, []string{"d1", "d2"}, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			queued, shed := AdmitDocuments(tc.docs, tc.capacity)
			if !reflect.DeepEqual(queued, tc.wantQueued) {
				t.Errorf("queued = %v, want %v", queued, tc.wantQueued)
			}
			if !reflect.DeepEqual(shed, tc.wantShed) {
				t.Errorf("shed = %v, want %v", shed, tc.wantShed)
			}
		})
	}
}

func TestQueueNeverAcceptsMoreThanCapacity(t *testing.T) {
	docs := make([]string, 1000)
	for i := range docs {
		docs[i] = "d" + strconv.Itoa(i)
	}

	for _, capacity := range []int{1, 7, 64, 512} {
		queued, shed := AdmitDocuments(docs, capacity)
		if len(queued) != capacity {
			t.Errorf("capacity %d: queued %d documents, want %d", capacity, len(queued), capacity)
		}
		if len(queued)+len(shed) != len(docs) {
			t.Errorf("capacity %d: queued %d + shed %d, want %d", capacity, len(queued), len(shed), len(docs))
		}
	}
}

func TestSheddingStartsExactlyAtTheLimit(t *testing.T) {
	docs := []string{"a", "b", "c", "d", "e"}
	queued, shed := AdmitDocuments(docs, 3)
	if !reflect.DeepEqual(queued, []string{"a", "b", "c"}) {
		t.Errorf("queued = %v, want [a b c]", queued)
	}
	if !reflect.DeepEqual(shed, []string{"d", "e"}) {
		t.Errorf("shed = %v, want [d e]", shed)
	}
}
