// Package catalogdrain — Gopher Workplace challenge.
package catalogdrain

// DrainReport says which catalog entries the reindex pool finished and which
// ones were never handed out because the deploy asked the pool to stop.
type DrainReport struct {
	Reindexed []string
	Skipped   []string
}

// DrainCatalog reindexes the catalog with a pool of workers that drains
// gracefully: once shutdown is closed the feeder stops handing out new SKUs,
// but every SKU already taken by a worker is finished, never abandoned.
//
// Both report slices come back sorted, so a drain is reproducible. Every SKU
// appears in exactly one of them.
//
// Examples:
//
//	DrainCatalog(open shutdown, ["a" "b"], 2, reindex)   => {["idx:a" "idx:b"] []}
//	DrainCatalog(closed shutdown, ["a" "b"], 2, reindex) => {[] ["a" "b"]}
//	DrainCatalog(open shutdown, nil, 2, reindex)         => {[] []}
func DrainCatalog(shutdown <-chan struct{}, skus []string, workers int, reindex func(string) string) DrainReport {
	// TODO(candidate): implement this.
	panic("not implemented")
}
