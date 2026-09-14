// Package suggesttake — Gopher Workplace challenge.
package suggesttake

// TakeSuggestions streams the raw suggestion feed through a filter stage and a
// take stage: the filter forwards only suggestions the ranker accepts, and the
// take stage collects the first sample of them and shuts the pipeline down.
//
// The feed is effectively unbounded in production, so the upstream stages must
// stop as soon as the sample is full.
//
// Examples:
//
//	TakeSuggestions(["go-a" "x" "go-b"], keep, 2, render) => ["s:go-a" "s:go-b"]
//	TakeSuggestions(["x"], keep, 2, render)               => []
//	TakeSuggestions(nil, keep, 2, render)                 => []
func TakeSuggestions(feed []string, keep func(string) bool, sample int, render func(string) string) []string {
	out := []string{}
	if len(feed) == 0 || sample < 1 {
		return out
	}

	stop := make(chan struct{})

	raw := make(chan string)
	go func() {
		defer close(raw)
		for _, s := range feed {
			select {
			case <-stop:
				return
			case raw <- s:
			}
		}
	}()

	matched := make(chan string)
	go func() {
		defer close(matched)
		for s := range raw {
			if !keep(s) {
				continue
			}
			select {
			case <-stop:
				return
			case matched <- s:
			}
		}
	}()

	// CHANGE CODE BELOW THIS LINE
	for s := range matched {
		out = append(out, render(s))
		if len(out) == sample {
			break
		}
	}
	// CHANGE CODE ABOVE THIS LINE

	return out
}
