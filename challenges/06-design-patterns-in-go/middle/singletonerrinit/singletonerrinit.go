// Package singletonerrinit — Gopher Workplace challenge.
package singletonerrinit

import (
	"errors"
	"sync"
)

// ErrNoDSN is reported when the connection string is empty.
var ErrNoDSN = errors.New("singletonerrinit: empty DSN")

// Pool is the process-wide connection pool.
type Pool struct {
	DSN string
}

// Close releases the pool.
func (p *Pool) Close() { p.DSN = "" }

// dsn is the connection string the opener reads.
var dsn string

// SetDSN sets the connection string used by the next successful initialisation.
func SetDSN(s string) { dsn = s }

// attempts counts how many times the opener ran.
var attempts int

// Attempts reports how many times initialisation has been attempted.
func Attempts() int { return attempts }

// open builds the pool. It fails when the DSN is empty.
func open() (*Pool, error) {
	attempts++
	if dsn == "" {
		return nil, ErrNoDSN
	}
	return &Pool{DSN: dsn}, nil
}

var (
	mu       sync.Mutex
	instance *Pool
)

// Get returns the process-wide pool, opening it on first use.
//
// Unlike a sync.Once singleton, a failed initialisation is not final: the error is
// returned to the caller and the next call tries again. Once initialisation has
// succeeded, the same pool is returned forever and the opener never runs again.
//
// Get is called from many goroutines: one successful open, no torn state.
//
// Examples:
//
//	SetDSN("")            ; Get() => nil, ErrNoDSN   (Attempts 1)
//	SetDSN("postgres://x"); Get() => pool, nil       (Attempts 2)
//	                        Get() => the same pool   (Attempts 2)
func Get() (*Pool, error) {
	// TODO(candidate): open once successfully, retrying after failures.
	panic("not implemented")
}

// Reset drops the initialised pool so the next Get opens a new one. It exists for
// tests.
func Reset() {
	// TODO(candidate): forget the current instance.
	panic("not implemented")
}
