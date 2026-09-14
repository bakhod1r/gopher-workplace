package failfastlatebug

import (
	"errors"
	"testing"
)

func ledger(t *testing.T) *Ledger {
	t.Helper()
	return NewLedger(map[string]int{"alice": 100, "bob": 50})
}

func assertUntouched(t *testing.T, l *Ledger) {
	t.Helper()

	if l.Balance("alice") != 100 || l.Balance("bob") != 50 {
		t.Errorf("balances = alice:%d bob:%d, want 100/50", l.Balance("alice"), l.Balance("bob"))
	}
	if n := len(l.Audit()); n != 0 {
		t.Errorf("audit has %d lines (%v), want none: a rejected transfer leaves no trace", n, l.Audit())
	}
	if n := len(l.Emails()); n != 0 {
		t.Errorf("%d notifications sent (%v), want none", n, l.Emails())
	}
}

func TestSuccessfulTransfer(t *testing.T) {
	l := ledger(t)

	if err := l.Transfer("alice", "bob", 30); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}
	if l.Balance("alice") != 70 || l.Balance("bob") != 80 {
		t.Errorf("balances = alice:%d bob:%d, want 70/80", l.Balance("alice"), l.Balance("bob"))
	}
	if len(l.Audit()) != 2 {
		t.Errorf("audit = %v, want a debit and a credit line", l.Audit())
	}
	if len(l.Emails()) != 1 {
		t.Errorf("emails = %v, want one", l.Emails())
	}
}

func TestTransferOfTheWholeBalance(t *testing.T) {
	l := ledger(t)

	if err := l.Transfer("alice", "bob", 100); err != nil {
		t.Fatalf("err = %v, want nil: the exact balance is affordable", err)
	}
	if l.Balance("alice") != 0 {
		t.Errorf("alice = %d, want 0", l.Balance("alice"))
	}
}

func TestUnknownDestination(t *testing.T) {
	l := ledger(t)

	err := l.Transfer("alice", "nobody", 30)

	if !errors.Is(err, ErrNoSuchAccount) {
		t.Errorf("err = %v, want ErrNoSuchAccount", err)
	}
	assertUntouched(t, l)
}

func TestUnknownSource(t *testing.T) {
	l := ledger(t)

	err := l.Transfer("nobody", "bob", 30)

	if !errors.Is(err, ErrNoSuchAccount) {
		t.Errorf("err = %v, want ErrNoSuchAccount", err)
	}
	assertUntouched(t, l)
}

func TestUnknownSourceDoesNotCreateAnAccount(t *testing.T) {
	l := ledger(t)

	_ = l.Transfer("nobody", "bob", 30)

	if got := l.Balance("nobody"); got != 0 {
		t.Errorf("nobody's balance = %d, want 0: a rejected transfer must not open an account", got)
	}
}

func TestInsufficientFunds(t *testing.T) {
	l := ledger(t)

	err := l.Transfer("alice", "bob", 10_000)

	if !errors.Is(err, ErrInsufficientFunds) {
		t.Errorf("err = %v, want ErrInsufficientFunds", err)
	}
	assertUntouched(t, l)
}

func TestNegativeAmount(t *testing.T) {
	l := ledger(t)

	err := l.Transfer("alice", "bob", -30)

	if !errors.Is(err, ErrBadAmount) {
		t.Errorf("err = %v, want ErrBadAmount", err)
	}
	assertUntouched(t, l)
}

func TestZeroAmount(t *testing.T) {
	l := ledger(t)

	err := l.Transfer("alice", "bob", 0)

	if !errors.Is(err, ErrBadAmount) {
		t.Errorf("err = %v, want ErrBadAmount", err)
	}
	assertUntouched(t, l)
}

func TestSameAccount(t *testing.T) {
	l := ledger(t)

	err := l.Transfer("alice", "alice", 30)

	if !errors.Is(err, ErrSameAccount) {
		t.Errorf("err = %v, want ErrSameAccount", err)
	}
	assertUntouched(t, l)
}

func TestNoMoneyIsCreatedOrDestroyed(t *testing.T) {
	l := ledger(t)
	total := l.Balance("alice") + l.Balance("bob")

	_ = l.Transfer("alice", "nobody", 30)
	_ = l.Transfer("alice", "bob", 10_000)
	_ = l.Transfer("alice", "bob", -5)
	_ = l.Transfer("alice", "bob", 20)

	if got := l.Balance("alice") + l.Balance("bob"); got != total {
		t.Errorf("total = %d, want %d: rejected transfers moved money", got, total)
	}
}

func TestRepeatedRejectionsDoNotAccumulate(t *testing.T) {
	l := ledger(t)

	for range 10 {
		_ = l.Transfer("alice", "bob", 10_000)
	}

	assertUntouched(t, l)
}

func TestAuditRecordsOnlyWhatHappened(t *testing.T) {
	l := ledger(t)

	_ = l.Transfer("alice", "bob", 10_000)
	_ = l.Transfer("alice", "bob", 25)

	if len(l.Audit()) != 2 {
		t.Errorf("audit = %v, want exactly the two lines of the successful transfer", l.Audit())
	}
}
