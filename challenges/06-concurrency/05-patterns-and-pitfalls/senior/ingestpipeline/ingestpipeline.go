// Package ingestpipeline — Gopher Workplace challenge.
package ingestpipeline

// Record is one parsed log line on its way to the search index.
type Record struct {
	Level   string
	Message string
}

// IngestLines streams raw log lines through a three-stage pipeline — read,
// parse-and-filter, index — and returns the index IDs in input order.
//
// Examples:
//
//	IngestLines(["err disk" "info ok"], parse, index) => ["idx:disk"]
//	IngestLines(["info ok"], parse, index)            => []
//	IngestLines(nil, parse, index)                    => []
func IngestLines(lines []string, parse func(string) (Record, bool), index func(Record) string) []string {
	raw := make(chan string)
	go func() {
		defer close(raw)
		for _, line := range lines {
			raw <- line
		}
	}()

	parsed := make(chan Record)
	// CHANGE CODE BELOW THIS LINE
	go func() {
		for line := range raw {
			rec, ok := parse(line)
			if !ok {
				continue
			}
			parsed <- rec
		}
	}()
	// CHANGE CODE ABOVE THIS LINE

	out := []string{}
	for rec := range parsed {
		out = append(out, index(rec))
	}
	return out
}
