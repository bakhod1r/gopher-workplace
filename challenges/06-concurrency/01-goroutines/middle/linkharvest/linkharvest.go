// Package linkharvest — Gopher Workplace challenge.
package linkharvest

// HarvestLinks walks the link graph from every seed down to the given depth,
// fetching each newly discovered page in its own goroutine, and returns every
// URL it visited, sorted. A page is fetched at most once no matter how many
// pages link to it; a depth of zero or less visits nothing.
//
// Examples:
//
//	HarvestLinks([]string{"/"}, 1, fetch)   => ["/"]
//	HarvestLinks([]string{"/"}, 2, fetch)   => ["/", "/a", "/b"]
//	HarvestLinks(nil, 3, fetch)             => []
func HarvestLinks(seeds []string, depth int, fetch func(url string) []string) []string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
