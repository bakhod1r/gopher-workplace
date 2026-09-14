// Package shipmenttracker — Gopher Workplace challenge.
package shipmenttracker

// TrackShipments looks up the carrier status of every shipment through a fixed
// pool of worker goroutines and returns the statuses in input order, using
// "unknown" for a lookup that failed. The pool size never grows with the number
// of shipments, because the carrier only grants a handful of concurrent
// sessions.
//
// A workers value of zero or less is treated as one.
//
// Examples:
//
//	TrackShipments([]string{"1Z1", "1Z2"}, 2, track)  => ["delivered" "delivered"]
//	TrackShipments([]string{"void"}, 4, track)        => ["unknown"]
//	TrackShipments(nil, 4, track)                     => []
func TrackShipments(ids []string, workers int, track func(id string) (string, error)) []string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
