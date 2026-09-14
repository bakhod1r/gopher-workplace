// Package tracespooler — Gopher Workplace challenge.
package tracespooler

// SpoolSpans runs export against every target concurrently and collects the
// readings into a map keyed by target. The first failing target aborts the
// whole run: the error is returned and the partial map is dropped.
//
// Examples:
//
//	SpoolSpans([]string{"a", "b"}, ok)   => map[a:ok-a b:ok-b], nil
//	SpoolSpans([]string{"a", "bad"}, f)  => nil, errUnreachable
//	SpoolSpans(nil, ok)                  => map[], nil
func SpoolSpans(collectors []string, export func(string) (string, error)) (map[string]string, error) {
	type reading struct {
		target string
		value  string
		err    error
	}

	// CHANGE CODE BELOW THIS LINE
	readings := make(chan reading)
	// CHANGE CODE ABOVE THIS LINE

	for _, target := range collectors {
		go func(target string) {
			value, err := export(target)
			readings <- reading{target: target, value: value, err: err}
		}(target)
	}

	out := make(map[string]string, len(collectors))
	for range collectors {
		r := <-readings
		if r.err != nil {
			return nil, r.err
		}
		out[r.target] = r.value
	}
	return out, nil
}
