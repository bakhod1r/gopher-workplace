// Package sitemapfetcher — Gopher Workplace challenge.
package sitemapfetcher

// FetchSitemaps runs fetch against every target concurrently and collects the
// readings into a map keyed by target. The first failing target aborts the
// whole run: the error is returned and the partial map is dropped.
//
// Examples:
//
//	FetchSitemaps([]string{"a", "b"}, ok)   => map[a:ok-a b:ok-b], nil
//	FetchSitemaps([]string{"a", "bad"}, f)  => nil, errUnreachable
//	FetchSitemaps(nil, ok)                  => map[], nil
func FetchSitemaps(hosts []string, fetch func(string) (string, error)) (map[string]string, error) {
	type reading struct {
		target string
		value  string
		err    error
	}

	// CHANGE CODE BELOW THIS LINE
	readings := make(chan reading)
	// CHANGE CODE ABOVE THIS LINE

	for _, target := range hosts {
		go func(target string) {
			value, err := fetch(target)
			readings <- reading{target: target, value: value, err: err}
		}(target)
	}

	out := make(map[string]string, len(hosts))
	for range hosts {
		r := <-readings
		if r.err != nil {
			return nil, r.err
		}
		out[r.target] = r.value
	}
	return out, nil
}
