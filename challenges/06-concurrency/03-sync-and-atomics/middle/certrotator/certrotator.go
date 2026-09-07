// Package certrotator — Gopher Workplace challenge.
package certrotator

import (
	"sync"
	"sync/atomic"
)

// Cert is one issued TLS certificate.
type Cert struct {
	Serial int64
	PEM    string
}

// Rotator holds the TLS certificate every inbound connection reads. Issuing a
// certificate is expensive, so the first one is minted lazily on first use —
// exactly once, however many connections arrive together — and later rotations
// are serialised by a mutex so two overlapping renewals cannot both publish.
// Readers do neither: they load a pointer and are done, which matters when the
// read happens on every handshake.
type Rotator struct {
	once      sync.Once
	mu        sync.Mutex // serialises rotations, never taken by readers
	cur       atomic.Pointer[Cert]
	nextSer   atomic.Int64
	rotations atomic.Int64
	issue     func(serial int64) Cert
}

// NewRotator returns a Rotator that mints certificates with issue. No
// certificate is issued until one is first needed.
//
// Examples:
//
//	NewRotator(mint).Issued()    => 0
//	NewRotator(mint).Rotations() => 0
func NewRotator(issue func(serial int64) Cert) *Rotator {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Current returns the certificate in force, minting the first one on first
// call. issue runs exactly once for that first certificate no matter how many
// goroutines ask at the same moment.
//
// Examples:
//
//	r := NewRotator(mint); r.Current().Serial => 1
//	r.Current(); r.Current(); r.Issued()      => 1
func (r *Rotator) Current() Cert {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Rotate mints a replacement certificate and publishes it, returning the new
// one. Rotations are serialised, so serial numbers never repeat and never skip.
//
// Examples:
//
//	r := NewRotator(mint); r.Rotate().Serial => 2 (1 was the lazily-minted first)
//	r.Rotate(); r.Rotations()                => 1
func (r *Rotator) Rotate() Cert {
	// TODO(candidate): implement this.
	panic("not implemented")
}

// Issued returns how many certificates have been minted.
func (r *Rotator) Issued() int64 { return r.nextSer.Load() }

// Rotations returns how many times the certificate was replaced.
func (r *Rotator) Rotations() int64 { return r.rotations.Load() }

// Serial returns the serial number in force, or 0 before the first use.
func (r *Rotator) Serial() int64 {
	c := r.cur.Load()
	if c == nil {
		return 0
	}
	return c.Serial
}
