// Package bridgeignoresok — Gopher Workplace challenge.
package bridgeignoresok

// ShipManifests flattens a sequence of per-warehouse manifest batches into one
// shipping stream. Each batch becomes its own channel, a channel of channels
// carries them in order, and the bridge drains one before taking the next.
//
// Examples:
//
//	ShipManifests([["o1" "o2"] ["o3"]], label) => ["lbl:o1" "lbl:o2" "lbl:o3"]
//	ShipManifests([nil ["o1"]], label)         => ["lbl:o1"]
//	ShipManifests(nil, label)                  => []
func ShipManifests(batches [][]string, label func(string) string) []string {
	out := []string{}
	if len(batches) == 0 {
		return out
	}

	chanStream := make(chan (<-chan string))
	go func() {
		defer close(chanStream)
		for _, batch := range batches {
			stream := make(chan string, len(batch))
			for _, order := range batch {
				stream <- order
			}
			close(stream)
			chanStream <- stream
		}
	}()

	bridged := make(chan string)
	go func() {
		defer close(bridged)
		for {
			// CHANGE CODE BELOW THIS LINE
			stream := <-chanStream
			// CHANGE CODE ABOVE THIS LINE

			for order := range stream {
				bridged <- order
			}
		}
	}()

	for order := range bridged {
		out = append(out, label(order))
	}
	return out
}
