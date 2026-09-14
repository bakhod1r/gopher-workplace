package facadeorder

import (
	"slices"
	"testing"
)

func TestNewStartsEmpty(t *testing.T) {
	s := New()
	if len(s.Steps()) != 0 {
		t.Errorf("Steps() = %v, want empty before any order", s.Steps())
	}
}

func TestPlaceOrderCallsEverySubsystem(t *testing.T) {
	s := New()
	s.PlaceOrder("kb-01", 2, 4500, "12 Main St")

	want := []string{
		"inventory: reserve kb-01 x2",
		"payment: charge 4500",
		"shipping: schedule kb-01 to 12 Main St",
	}
	if !slices.Equal(s.Steps(), want) {
		t.Errorf("Steps() = %v, want %v", s.Steps(), want)
	}
}

func TestSubsystemsShareOneJournal(t *testing.T) {
	s := New()
	s.PlaceOrder("a", 1, 100, "here")

	if n := len(s.Steps()); n != 3 {
		t.Fatalf("Steps() has %d entries, want 3: all three subsystems must write to the same journal", n)
	}
}

func TestPlaceOrderIsInDependencyOrder(t *testing.T) {
	s := New()
	s.PlaceOrder("x", 1, 1, "y")
	steps := s.Steps()

	if len(steps) != 3 {
		t.Fatalf("Steps() = %v, want 3 entries", steps)
	}
	if steps[0][:9] != "inventory" {
		t.Errorf("first step = %q, want the inventory reservation", steps[0])
	}
	if steps[1][:7] != "payment" {
		t.Errorf("second step = %q, want the charge (nothing is charged before stock is held)", steps[1])
	}
	if steps[2][:8] != "shipping" {
		t.Errorf("third step = %q, want the delivery (nothing ships before it is paid for)", steps[2])
	}
}

func TestTwoOrdersAppend(t *testing.T) {
	s := New()
	s.PlaceOrder("a", 1, 10, "one")
	s.PlaceOrder("b", 3, 20, "two")

	want := []string{
		"inventory: reserve a x1",
		"payment: charge 10",
		"shipping: schedule a to one",
		"inventory: reserve b x3",
		"payment: charge 20",
		"shipping: schedule b to two",
	}
	if !slices.Equal(s.Steps(), want) {
		t.Errorf("Steps() = %v, want %v", s.Steps(), want)
	}
}

func TestStoresAreIndependent(t *testing.T) {
	a := New()
	b := New()
	a.PlaceOrder("a", 1, 10, "one")

	if len(b.Steps()) != 0 {
		t.Errorf("second store saw %v, want empty: each New must build its own journal", b.Steps())
	}
}
