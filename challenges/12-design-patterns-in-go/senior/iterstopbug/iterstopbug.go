// Package iterstopbug — Gopher Workplace challenge.
package iterstopbug

import (
	"iter"
	"strings"
)

// Log is an append-only buffer of entries. The zero Log is ready to use.
type Log struct {
	entries []string
	reads   int
}

// Append adds an entry.
func (l *Log) Append(entry string) { l.entries = append(l.entries, entry) }

// Reads reports how many entries have been handed to a consumer since the last
// ResetReads. It counts production, so a consumer that stops early leaves it low.
func (l *Log) Reads() int { return l.reads }

// ResetReads zeroes the read counter.
func (l *Log) ResetReads() { l.reads = 0 }

// Entries returns an iterator over the log entries, oldest first.
//
// A consumer stops the iteration by returning false from yield — which is what a
// break in a range loop does. Once that happens, Entries must return immediately:
// it may not call yield again, and it must not read any further entry.
//
// Examples:
//
//	for e := range l.Entries() { ... }         // every entry, oldest first
//	for e := range l.Entries() { break }       // one entry produced, then stop
func (l *Log) Entries() iter.Seq[string] {
	return func(yield func(string) bool) {
		// CHANGE CODE BELOW THIS LINE
		for _, e := range l.entries {
			l.reads++
			yield(e)
		}
		// CHANGE CODE ABOVE THIS LINE
	}
}

// FirstWithPrefix returns the first entry starting with prefix, and true. It
// stops the iteration as soon as it has an answer.
func (l *Log) FirstWithPrefix(prefix string) (string, bool) {
	for e := range l.Entries() {
		if strings.HasPrefix(e, prefix) {
			return e, true
		}
	}
	return "", false
}
