// Package handoffdesk — Gopher Workplace challenge.
package handoffdesk

import (
	"sync"
	"sync/atomic"
)

// Desk is the hand-off point between the intake service and the fulfilment
// workers: parcels are dropped on it and collected by whoever is free.
type Desk struct {
	mu      sync.Mutex
	cond    *sync.Cond
	parcels []string
	waiting atomic.Int64
}

// NewDesk returns an empty desk.
func NewDesk() *Desk {
	d := &Desk{}
	d.cond = sync.NewCond(&d.mu)
	return d
}

// Drop leaves a parcel on the desk and wakes one collector.
//
// Examples:
//
//	d.Drop("p-1"); d.Len()  => 1
func (d *Desk) Drop(parcel string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.parcels = append(d.parcels, parcel)
	d.cond.Signal()
}

// Collect blocks until a parcel is on the desk and takes the oldest one.
//
// Examples:
//
//	d.Drop("p-1"); d.Collect()  => "p-1"
func (d *Desk) Collect() string {
	// CHANGE CODE BELOW THIS LINE
	d.mu.Lock()
	d.waiting.Add(1)
	empty := len(d.parcels) == 0
	d.mu.Unlock()

	for empty {
		d.cond.Wait()
		d.mu.Lock()
		empty = len(d.parcels) == 0
		d.mu.Unlock()
	}

	d.mu.Lock()
	d.waiting.Add(-1)
	parcel := d.parcels[0]
	d.parcels = d.parcels[1:]
	d.mu.Unlock()
	return parcel
	// CHANGE CODE ABOVE THIS LINE
}

// Len reports how many parcels are on the desk.
func (d *Desk) Len() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.parcels)
}

// Waiting reports how many collectors are parked at the desk.
func (d *Desk) Waiting() int64 { return d.waiting.Load() }
