// Package deviceheartbeat — Gopher Workplace challenge.
package deviceheartbeat

import "time"

// AwaitHeartbeat waits up to within for the next heartbeat from a fleet
// device. It returns the device ID and true on a heartbeat, or "" and false if
// the deadline passes first or the beats stream is closed. A within of zero or
// less means "check right now and do not wait".
//
// Examples:
//
//	beats: dev-7 buffered, within 1s => "dev-7", true
//	beats: empty and open, within 20ms => "", false
//	beats: closed,         within 1s  => "", false
func AwaitHeartbeat(beats <-chan string, within time.Duration) (string, bool) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
