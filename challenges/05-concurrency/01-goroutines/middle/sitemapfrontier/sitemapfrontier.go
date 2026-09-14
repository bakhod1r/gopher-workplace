// Package sitemapfrontier — Gopher Workplace challenge.
package sitemapfrontier

// ExpandFrontier walks a sitemap exactly two levels deep: every root is
// expanded in its own goroutine, and every URL that comes back is expanded in a
// nested goroutine of its own. It returns every URL seen — roots, children and
// grandchildren — de-duplicated and sorted. Grandchildren are recorded but not
// expanded; the next crawl cycle owns them.
//
// Examples:
//
//	ExpandFrontier([]string{"/"}, expand)          => ["/", "/a", "/b"]
//	ExpandFrontier([]string{"/x", "/x"}, expand)   => ["/x"]
//	ExpandFrontier(nil, expand)                    => []
func ExpandFrontier(roots []string, expand func(url string) []string) []string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
