// Package csvimportstages — Gopher Workplace challenge.
package csvimportstages

import "context"

// Contact is one parsed row of the uploaded CSV.
type Contact struct {
	Line  int
	Email string
}

// ImportContacts pushes the uploaded CSV through a three-stage pipeline —
// read, parse, insert — where each stage is a goroutine joined to the next by
// a channel. Because a single goroutine owns each stage, the inserted IDs come
// back in file order for free.
//
// The stages share one cancellable context. The first parse or insert failure
// cancels it and is returned with a nil slice, so a bad upload never leaves
// half the rows inserted while the reader keeps streaming.
//
// Examples:
//
//	ImportContacts(live ctx, ["a@x" "b@x"], parse, insert) => ["row1:a@x" "row2:b@x"]
//	ImportContacts(live ctx, ["a@x" "nope"], parse, insert) => errParse
//	ImportContacts(cancelled ctx, ["a@x"], parse, insert)   => context.Canceled
func ImportContacts(ctx context.Context, lines []string, parse func(line int, raw string) (Contact, error), insert func(context.Context, Contact) (string, error)) ([]string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
