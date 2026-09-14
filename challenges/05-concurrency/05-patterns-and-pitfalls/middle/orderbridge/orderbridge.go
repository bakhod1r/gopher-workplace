// Package orderbridge — Gopher Workplace challenge.
package orderbridge

// ShipManifests flattens a sequence of per-warehouse order batches into one
// continuous shipping stream using the bridge pattern: each batch becomes its
// own channel, a channel of channels carries them in order, and the bridge
// drains one before moving to the next.
//
// The shipping labels come back in batch order, then order-within-batch order.
// Every stage selects on done, so closing done stops the stream immediately
// without leaking a goroutine.
//
// Examples:
//
//	ShipManifests(open done, [["o1" "o2"] ["o3"]], label) => ["lbl:o1" "lbl:o2" "lbl:o3"]
//	ShipManifests(open done, [nil ["o1"]], label)         => ["lbl:o1"]
//	ShipManifests(closed done, [["o1"]], label)           => []
func ShipManifests(done <-chan struct{}, batches [][]string, label func(string) string) []string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
