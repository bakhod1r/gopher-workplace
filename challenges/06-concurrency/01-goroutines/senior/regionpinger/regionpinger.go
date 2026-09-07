// Package regionpinger — Gopher Workplace challenge.
package regionpinger

// PingRegions runs ping against every target concurrently and collects the
// readings into a map keyed by target. The first failing target aborts the
// whole run: the error is returned and the partial map is dropped.
//
// Examples:
//
//	PingRegions([]string{"a", "b"}, ok)   => map[a:ok-a b:ok-b], nil
//	PingRegions([]string{"a", "bad"}, f)  => nil, errUnreachable
//	PingRegions(nil, ok)                  => map[], nil
func PingRegions(regions []string, ping func(string) (string, error)) (map[string]string, error) {
	type reading struct {
		target string
		value  string
		err    error
	}

	// CHANGE CODE BELOW THIS LINE
	readings := make(chan reading)
	// CHANGE CODE ABOVE THIS LINE

	for _, target := range regions {
		go func(target string) {
			value, err := ping(target)
			readings <- reading{target: target, value: value, err: err}
		}(target)
	}

	out := make(map[string]string, len(regions))
	for range regions {
		r := <-readings
		if r.err != nil {
			return nil, r.err
		}
		out[r.target] = r.value
	}
	return out, nil
}
