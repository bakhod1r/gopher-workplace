// Package mergedropstail — Gopher Workplace challenge.
package mergedropstail

import "sort"

// MergeFeeds merges the primary and backup event feeds into one stream and
// returns every rendered event, sorted.
//
// The two feeds are wildly different lengths — the primary usually goes quiet
// long before the backup does — so the merge must keep draining whichever feed
// is still producing.
//
// Examples:
//
//	MergeFeeds(["p1"], ["b1" "b2"], render) => ["e:b1" "e:b2" "e:p1"]
//	MergeFeeds(nil, ["b1"], render)         => ["e:b1"]
//	MergeFeeds(nil, nil, render)            => []
func MergeFeeds(primary, backup []string, render func(string) string) []string {
	out := []string{}
	if len(primary) == 0 && len(backup) == 0 {
		return out
	}

	feed := func(events []string) <-chan string {
		ch := make(chan string)
		go func() {
			defer close(ch)
			for _, e := range events {
				ch <- e
			}
		}()
		return ch
	}

	a, b := feed(primary), feed(backup)
	for a != nil || b != nil {
		select {
		case v, ok := <-a:
			// CHANGE CODE BELOW THIS LINE
			if !ok {
				return sorted(out)
			}
			// CHANGE CODE ABOVE THIS LINE
			out = append(out, render(v))
		case v, ok := <-b:
			if !ok {
				b = nil
				continue
			}
			out = append(out, render(v))
		}
	}

	return sorted(out)
}

func sorted(s []string) []string {
	sort.Strings(s)
	return s
}
