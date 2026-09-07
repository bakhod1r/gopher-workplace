package catalogindex

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestPutAndReindex(t *testing.T) {
	cases := []struct {
		name     string
		puts     [][2]string
		reindex  bool
		category string
		want     []string
	}{
		{"single_product", [][2]string{{"sku-1", "tools"}}, false, "tools", []string{"sku-1"}},
		{"two_categories", [][2]string{{"sku-1", "tools"}, {"sku-2", "toys"}}, false, "toys", []string{"sku-2"}},
		{"same_category", [][2]string{{"sku-2", "tools"}, {"sku-1", "tools"}}, false, "tools", []string{"sku-1", "sku-2"}},
		{"reindex_rebuilds", [][2]string{{"sku-1", "tools"}, {"sku-2", "tools"}}, true, "tools", []string{"sku-1", "sku-2"}},
		{"unknown_category", [][2]string{{"sku-1", "tools"}}, true, "toys", []string{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewStore()
			for _, p := range tc.puts {
				s.Put(p[0], p[1])
			}
			if tc.reindex {
				s.Reindex()
			}
			if got := s.Skus(tc.category); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Skus(%q) = %v, want %v", tc.category, got, tc.want)
			}
			if got := s.Len(); got != len(tc.puts) {
				t.Errorf("Len() = %d, want %d", got, len(tc.puts))
			}
		})
	}
}

// TestImportDuringReindex is the regression test: the import pipeline writes
// while the background job rebuilds the index — the normal production state.
func TestImportDuringReindex(t *testing.T) {
	const (
		puts     = 2000
		reindexs = 2000
	)
	s := NewStore()

	done := make(chan struct{})
	go func() {
		defer close(done)
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			for i := 0; i < puts; i++ {
				s.Put(fmt.Sprintf("sku-%d", i), fmt.Sprintf("cat-%d", i%4))
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < reindexs; i++ {
				s.Reindex()
			}
		}()
		wg.Wait()
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("store deadlocked: Put and Reindex take the two mutexes in opposite orders")
	}

	if got := s.Len(); got != puts {
		t.Errorf("Len() = %d, want %d", got, puts)
	}
	s.Reindex()
	total := 0
	for i := 0; i < 4; i++ {
		total += len(s.Skus(fmt.Sprintf("cat-%d", i)))
	}
	if total != puts {
		t.Errorf("indexed %d skus, want %d", total, puts)
	}
}
