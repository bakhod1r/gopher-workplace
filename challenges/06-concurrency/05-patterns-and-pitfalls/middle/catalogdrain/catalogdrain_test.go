package catalogdrain

import (
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func reindex(sku string) string { return "idx:" + sku }

func closedShutdown() chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}

func TestDrainCatalog(t *testing.T) {
	open := make(chan struct{})
	defer close(open)

	cases := []struct {
		name     string
		shutdown <-chan struct{}
		skus     []string
		workers  int
		want     DrainReport
	}{
		{"full_run", open, []string{"a", "b"}, 2,
			DrainReport{Reindexed: []string{"idx:a", "idx:b"}, Skipped: []string{}}},
		{"sorted_report", open, []string{"z", "a", "m"}, 3,
			DrainReport{Reindexed: []string{"idx:a", "idx:m", "idx:z"}, Skipped: []string{}}},
		{"single_worker", open, []string{"p", "q"}, 1,
			DrainReport{Reindexed: []string{"idx:p", "idx:q"}, Skipped: []string{}}},
		{"worker_count_floored", open, []string{"solo"}, 0,
			DrainReport{Reindexed: []string{"idx:solo"}, Skipped: []string{}}},
		{"empty_catalog", open, nil, 2,
			DrainReport{Reindexed: []string{}, Skipped: []string{}}},
		{"deploy_before_start", closedShutdown(), []string{"a", "b", "c"}, 3,
			DrainReport{Reindexed: []string{}, Skipped: []string{"a", "b", "c"}}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DrainCatalog(tc.shutdown, tc.skus, tc.workers, reindex)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("DrainCatalog() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestDrainCatalogAccountsForEverySKU(t *testing.T) {
	const n = 300
	skus := make([]string, n)
	for i := range skus {
		skus[i] = "sku-" + strconv.Itoa(i)
	}

	// The deploy signal fires while the pool is mid-run.
	shutdown := make(chan struct{})
	var once sync.Once

	got := DrainCatalog(shutdown, skus, 4, func(sku string) string {
		once.Do(func() { close(shutdown) })
		return reindex(sku)
	})

	seen := make(map[string]int, n)
	for _, r := range got.Reindexed {
		seen[strings.TrimPrefix(r, "idx:")]++
	}
	for _, s := range got.Skipped {
		seen[s]++
	}
	if len(got.Reindexed) == 0 {
		t.Error("no SKU was reindexed, want the in-flight work to finish")
	}
	if len(seen) != n {
		t.Fatalf("report covers %d SKUs, want %d", len(seen), n)
	}
	for _, sku := range skus {
		if seen[sku] != 1 {
			t.Fatalf("sku %q appears %d times in the report, want exactly 1", sku, seen[sku])
		}
	}
}
