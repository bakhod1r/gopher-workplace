// Package facadeorder — Gopher Workplace challenge.
package facadeorder

import "fmt"

// Journal records every subsystem call, in the order it happened.
type Journal struct {
	steps []string
}

// Record appends one step to the journal.
func (j *Journal) Record(step string) { j.steps = append(j.steps, step) }

// Steps returns the recorded steps.
func (j *Journal) Steps() []string { return j.steps }

// Inventory is the stock subsystem.
type Inventory struct{ J *Journal }

// Reserve holds qty units of sku.
func (s *Inventory) Reserve(sku string, qty int) {
	s.J.Record(fmt.Sprintf("inventory: reserve %s x%d", sku, qty))
}

// Payment is the billing subsystem.
type Payment struct{ J *Journal }

// Charge bills the customer, in cents.
func (s *Payment) Charge(cents int) {
	s.J.Record(fmt.Sprintf("payment: charge %d", cents))
}

// Shipping is the fulfilment subsystem.
type Shipping struct{ J *Journal }

// Schedule books a delivery of sku to addr.
func (s *Shipping) Schedule(sku, addr string) {
	s.J.Record(fmt.Sprintf("shipping: schedule %s to %s", sku, addr))
}

// Store is the facade over the three subsystems. Callers never touch the
// subsystems directly; they call PlaceOrder.
type Store struct {
	journal   *Journal
	inventory *Inventory
	payment   *Payment
	shipping  *Shipping
}

// New builds a Store whose three subsystems all write to one shared Journal.
//
// Examples:
//
//	New().Steps()  =>  [] (nothing has happened yet)
func New() *Store {
	// TODO(candidate): create one Journal and hand it to all three subsystems.
	panic("not implemented")
}

// Steps returns everything the subsystems have recorded so far, oldest first.
func (s *Store) Steps() []string { return s.journal.Steps() }

// PlaceOrder runs the whole checkout through the subsystems, in this order:
// reserve the stock, charge the customer, then schedule the delivery.
//
// The order is the contract: nothing is charged before the stock is held, and
// nothing ships before it is paid for. Each call appends to the same journal,
// so a second order continues after the first.
//
// Examples:
//
//	s := New()
//	s.PlaceOrder("kb-01", 2, 4500, "12 Main St")
//	s.Steps()  =>  ["inventory: reserve kb-01 x2",
//	                "payment: charge 4500",
//	                "shipping: schedule kb-01 to 12 Main St"]
func (s *Store) PlaceOrder(sku string, qty, cents int, addr string) {
	// TODO(candidate): call the three subsystems in the documented order.
	panic("not implemented")
}
