package histbucketedgebug

import (
	"reflect"
	"testing"
)

func TestBucketizeEdgeValueBelongsToItsBucket(t *testing.T) {
	got := Bucketize([]int64{1, 10, 11}, []int64{10})
	want := []int{2, 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Bucketize = %v, want %v — the edge is inclusive", got, want)
	}
}

func TestBucketizeMultipleBuckets(t *testing.T) {
	got := Bucketize([]int64{1, 5, 10, 50, 100, 101}, []int64{10, 100})
	want := []int{3, 2, 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Bucketize = %v, want %v", got, want)
	}
}

func TestBucketizeAllOverflow(t *testing.T) {
	got := Bucketize([]int64{200, 300}, []int64{10, 100})
	want := []int{0, 0, 2}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Bucketize = %v, want %v", got, want)
	}
}

func TestBucketizeNoBounds(t *testing.T) {
	got := Bucketize([]int64{1, 2}, nil)
	if !reflect.DeepEqual(got, []int{2}) {
		t.Errorf("Bucketize = %v, want [2]", got)
	}
}

func TestBucketizeNoValues(t *testing.T) {
	got := Bucketize(nil, []int64{10})
	if !reflect.DeepEqual(got, []int{0, 0}) {
		t.Errorf("Bucketize = %v, want [0 0]", got)
	}
}
