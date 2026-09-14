// Package idempotentretry — Gopher Workplace challenge.
package idempotentretry

import (
	"errors"
	"fmt"
	"sync/atomic"
)

// ErrTransient is a failure worth retrying: the request may or may not have been
// applied before the connection dropped.
var ErrTransient = errors.New("idempotentretry: connection reset")

// Charge sends one charge to the payment provider. key is the idempotency key:
// the provider applies at most one charge per key and returns the original
// result for a repeat.
type Charge func(key string, cents int) error

// nextKey hands out fresh idempotency keys.
var nextKey atomic.Int64

// NewKey returns a key that has never been used before.
func NewKey() string {
	return fmt.Sprintf("chg-%d", nextKey.Add(1))
}

// Do charges cents, retrying transient failures up to attempts times.
//
// A transient failure is ambiguous: the connection dropped, and the charge may
// already have been applied on the provider's side. That is exactly what the
// idempotency key is for — a retry must present the *same* key, so the provider
// recognises it as the same charge rather than a second one.
//
// Examples:
//
//	the first attempt fails transiently, the second succeeds  => one charge
func Do(cents, attempts int, charge Charge) error {
	var err error

	for i := 0; i < attempts; i++ {
		// CHANGE CODE BELOW THIS LINE
		key := NewKey()
		// CHANGE CODE ABOVE THIS LINE

		err = charge(key, cents)
		if err == nil {
			return nil
		}
		if !errors.Is(err, ErrTransient) {
			return err
		}
	}

	return err
}
