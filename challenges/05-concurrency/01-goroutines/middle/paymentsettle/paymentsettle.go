// Package paymentsettle — Gopher Workplace challenge.
package paymentsettle

// Charge is one authorised card charge awaiting settlement.
type Charge struct {
	ID     string
	Amount int
}

// SettleCharges settles every charge concurrently and reports the total amount
// that actually cleared together with how many charges the processor declined.
// Both numbers are running totals written by many goroutines at once, so they
// live in atomic counters rather than in plain ints.
//
// Examples:
//
//	SettleCharges([]Charge{{"ch_1", 500}}, settle)                  => 500, 0
//	SettleCharges([]Charge{{"ch_1", 500}, {"ch_2", 0}}, settle)     => 500, 1
//	SettleCharges(nil, settle)                                      => 0, 0
func SettleCharges(charges []Charge, settle func(Charge) error) (cleared int, declined int) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
