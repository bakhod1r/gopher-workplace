// Package firehosetee — Gopher Workplace challenge.
package firehosetee

// TeeStream duplicates the event firehose so the archiver and the live
// dashboard each see every event, in order. Neither consumer may starve the
// other: a value must be delivered to whichever side is ready first, and the
// tee moves on to the next event only once both have taken the current one.
// Both returned channels are closed when in is drained.
//
// Examples:
//
//	in: e1,e2 => archive: e1 e2 | live: e1 e2
//	in: e1    => archive: e1    | live: e1
//	in: none  => both closed, empty
func TeeStream(in <-chan string) (archive, live <-chan string) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
