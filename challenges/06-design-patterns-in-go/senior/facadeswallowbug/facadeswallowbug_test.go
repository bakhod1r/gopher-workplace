package facadeswallowbug

import (
	"errors"
	"slices"
	"testing"
)

var errDeclined = errors.New("card declined")

func ok(name string, calls *[]string) Subsystem {
	return SubsystemFunc{N: name, F: func(job string) error {
		*calls = append(*calls, name)
		return nil
	}}
}

func fails(name string, err error, calls *[]string) Subsystem {
	return SubsystemFunc{N: name, F: func(job string) error {
		*calls = append(*calls, name)
		return err
	}}
}

func TestPlaceSucceeds(t *testing.T) {
	var calls []string
	c := NewCheckout(ok("inventory", &calls), ok("payment", &calls))

	if err := c.Place("order-1"); err != nil {
		t.Fatalf("Place() error = %v, want nil", err)
	}
	if want := []string{"inventory", "payment"}; !slices.Equal(calls, want) {
		t.Errorf("calls = %v, want %v", calls, want)
	}
	if want := []string{"inventory ok", "payment ok"}; !slices.Equal(c.Log(), want) {
		t.Errorf("Log() = %v, want %v", c.Log(), want)
	}
}

func TestPlaceReportsTheFailure(t *testing.T) {
	var calls []string
	c := NewCheckout(ok("inventory", &calls), fails("payment", errDeclined, &calls))

	err := c.Place("order-1")
	if err == nil {
		t.Fatal("Place() error = nil, want the payment failure: a logged error is still an error the caller must see")
	}
	const want = "facadeswallowbug: payment: card declined"
	if err.Error() != want {
		t.Errorf("Place() error = %q, want %q", err.Error(), want)
	}
	if !errors.Is(err, errDeclined) {
		t.Errorf("errors.Is(err, errDeclined) = false for %v", err)
	}
}

func TestFailureStillLogs(t *testing.T) {
	var calls []string
	c := NewCheckout(ok("inventory", &calls), fails("payment", errDeclined, &calls))

	_ = c.Place("order-1")

	want := []string{"inventory ok", "payment failed: card declined"}
	if !slices.Equal(c.Log(), want) {
		t.Errorf("Log() = %v, want %v: the diagnostic line must stay", c.Log(), want)
	}
}

func TestFailureStopsLaterSubsystems(t *testing.T) {
	var calls []string
	c := NewCheckout(ok("inventory", &calls), fails("payment", errDeclined, &calls), ok("shipping", &calls))

	if err := c.Place("order-1"); err == nil {
		t.Fatal("Place() error = nil, want the payment failure")
	}
	want := []string{"inventory", "payment"}
	if !slices.Equal(calls, want) {
		t.Errorf("calls = %v, want %v: nothing ships for an order that was not paid", calls, want)
	}
}

func TestFirstSubsystemFails(t *testing.T) {
	var calls []string
	c := NewCheckout(fails("inventory", errors.New("out of stock"), &calls), ok("payment", &calls))

	err := c.Place("order-1")
	if err == nil {
		t.Fatal("Place() error = nil, want the inventory failure")
	}
	if len(calls) != 1 {
		t.Errorf("calls = %v, want only the inventory call", calls)
	}
}

func TestEmptyCheckout(t *testing.T) {
	c := NewCheckout()
	if err := c.Place("order-1"); err != nil {
		t.Errorf("Place() on no subsystems = %v, want nil", err)
	}
	if len(c.Log()) != 0 {
		t.Errorf("Log() = %v, want empty", c.Log())
	}
}
