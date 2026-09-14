package artifactgc

import (
	"errors"
	"reflect"
	"sync/atomic"
	"testing"
)

var errKeyLocked = errors.New("object is under legal hold")

var expired = map[string][]string{
	"npm":    {"lodash-1.0.0", "left-pad-0.0.1"},
	"docker": {"base:old", "locked"},
	"maven":  nil,
	"go":     {"mod-v1"},
}

func lister(calls *int64) func(string) []string {
	return func(bucket string) []string {
		atomic.AddInt64(calls, 1)
		return expired[bucket]
	}
}

func deleter(calls *int64) func(string, string) error {
	return func(bucket, key string) error {
		atomic.AddInt64(calls, 1)
		if key == "locked" {
			return errKeyLocked
		}
		return nil
	}
}

func TestCollectGarbage(t *testing.T) {
	cases := []struct {
		name        string
		buckets     []string
		wantDeleted int
		wantFailed  []string
	}{
		{"one_bucket", []string{"npm"}, 2, []string{}},
		{"locked_object", []string{"docker"}, 1, []string{"docker/locked"}},
		{"two_buckets", []string{"npm", "go"}, 3, []string{}},
		{"empty_bucket", []string{"maven"}, 0, []string{}},
		{"mixed_buckets", []string{"docker", "go", "maven"}, 2, []string{"docker/locked"}},
		{"no_buckets", nil, 0, []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var listCalls, delCalls int64
			deleted, failed := CollectGarbage(tc.buckets, lister(&listCalls), deleter(&delCalls))
			if deleted != tc.wantDeleted {
				t.Errorf("deleted = %d, want %d", deleted, tc.wantDeleted)
			}
			if !reflect.DeepEqual(failed, tc.wantFailed) {
				t.Errorf("failed = %v, want %v", failed, tc.wantFailed)
			}
			if listCalls != int64(len(tc.buckets)) {
				t.Errorf("list called %d times, want %d", listCalls, len(tc.buckets))
			}
			var wantDel int64
			for _, b := range tc.buckets {
				wantDel += int64(len(expired[b]))
			}
			if delCalls != wantDel {
				t.Errorf("delete called %d times, want %d", delCalls, wantDel)
			}
		})
	}
}
