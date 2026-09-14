// Package failfastlatebug — Gopher Workplace challenge.
package failfastlatebug

import (
	"errors"
	"fmt"
)

var (
	// ErrNoSuchAccount is returned when either side of a transfer is unknown.
	ErrNoSuchAccount = errors.New("failfastlatebug: no such account")
	// ErrBadAmount is returned for an amount that is not positive.
	ErrBadAmount = errors.New("failfastlatebug: amount must be positive")
	// ErrInsufficientFunds is returned when the source cannot cover the amount.
	ErrInsufficientFunds = errors.New("failfastlatebug: insufficient funds")
	// ErrSameAccount is returned when both sides are the same account.
	ErrSameAccount = errors.New("failfastlatebug: source and destination are the same")
)

// Ledger holds balances and the side effects a transfer produces. The side
// effects are the point of this exercise: the audit line is written to a log
// nobody can retract, and the notification is an email that has left the
// building. Neither can be undone by returning an error.
type Ledger struct {
	balances map[string]int
	audit    []string
	emails   []string
}

// NewLedger builds a ledger with the given opening balances.
func NewLedger(balances map[string]int) *Ledger {
	l := &Ledger{balances: make(map[string]int, len(balances))}
	for name, amount := range balances {
		l.balances[name] = amount
	}
	return l
}

// Balance reports an account's balance; missing accounts report 0.
func (l *Ledger) Balance(name string) int { return l.balances[name] }

// Audit returns the audit lines written so far.
func (l *Ledger) Audit() []string { return l.audit }

// Emails returns the notifications sent so far.
func (l *Ledger) Emails() []string { return l.emails }

// debit moves money out of an account.
func (l *Ledger) debit(name string, amount int) {
	l.balances[name] -= amount
}

// credit moves money into an account.
func (l *Ledger) credit(name string, amount int) {
	l.balances[name] += amount
}

// record appends an audit line. Once written, it is written.
func (l *Ledger) record(line string) {
	l.audit = append(l.audit, line)
}

// notify sends a notification. Once sent, it is sent.
func (l *Ledger) notify(to, subject string) {
	l.emails = append(l.emails, to+": "+subject)
}

// CHANGE CODE BELOW THIS LINE

// Transfer moves amount from one account to the other.
//
// It either happens completely or does not happen at all. A rejected transfer
// leaves **no** trace: balances untouched, no audit line, no notification. That
// is not a nicety — the audit log is append-only and the notification is an
// email, so a side effect produced before a failed check cannot be taken back by
// returning an error.
//
// The checks: both accounts must exist, they must differ, the amount must be
// positive, and the source must be able to cover it.
//
// Examples:
//
//	l.Transfer("alice", "bob", 30)      => nil, balances moved, 1 audit line, 1 email
//	l.Transfer("alice", "nobody", 30)   => ErrNoSuchAccount, nothing changed
//	l.Transfer("alice", "bob", 10_000)  => ErrInsufficientFunds, nothing changed
func (l *Ledger) Transfer(from, to string, amount int) error {
	l.debit(from, amount)
	l.record(fmt.Sprintf("debit %s %d", from, amount))

	if _, ok := l.balances[from]; !ok {
		return ErrNoSuchAccount
	}
	if _, ok := l.balances[to]; !ok {
		return ErrNoSuchAccount
	}
	if from == to {
		return ErrSameAccount
	}
	if amount <= 0 {
		return ErrBadAmount
	}
	if l.balances[from] < 0 {
		return ErrInsufficientFunds
	}

	l.credit(to, amount)
	l.record(fmt.Sprintf("credit %s %d", to, amount))
	l.notify(to, fmt.Sprintf("you received %d", amount))
	return nil
}

// CHANGE CODE ABOVE THIS LINE
