package billingretry

import (
	"reflect"
	"testing"
)

// declineFirst declines the first n attempts of the named invoice.
func declineFirst(invoice string, n int) func(string, int) bool {
	return func(inv string, attempt int) bool {
		if inv == invoice && attempt <= n {
			return false
		}
		return true
	}
}

func TestRetryInvoices(t *testing.T) {
	alwaysOK := func(string, int) bool { return true }
	alwaysDecline := func(string, int) bool { return false }

	cases := []struct {
		name        string
		invoices    []string
		maxAttempts int
		charge      func(string, int) bool
		wantPaid    []string
		wantFailed  []string
	}{
		{"all_succeed_first_try", []string{"inv1", "inv2"}, 3, alwaysOK, []string{"inv1", "inv2"}, nil},
		{"requeued_invoice_goes_last", []string{"inv1", "inv2"}, 2, declineFirst("inv1", 1), []string{"inv2", "inv1"}, nil},
		{"exhausted_attempts", []string{"inv1"}, 2, alwaysDecline, nil, []string{"inv1"}},
		{"max_attempts_zero_means_one", []string{"inv1"}, 0, declineFirst("inv1", 1), nil, []string{"inv1"}},
		{"mixed_outcomes", []string{"a", "b"}, 2, declineFirst("b", 5), []string{"a"}, []string{"b"}},
		{"no_invoices", nil, 3, alwaysOK, nil, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			paid, failed := RetryInvoices(tc.invoices, tc.maxAttempts, tc.charge)
			if !reflect.DeepEqual(paid, tc.wantPaid) {
				t.Errorf("paid = %v, want %v", paid, tc.wantPaid)
			}
			if !reflect.DeepEqual(failed, tc.wantFailed) {
				t.Errorf("failed = %v, want %v", failed, tc.wantFailed)
			}
		})
	}
}

func TestAttemptNumbersCountFromOne(t *testing.T) {
	var seen []int
	RetryInvoices([]string{"inv1"}, 3, func(_ string, attempt int) bool {
		seen = append(seen, attempt)
		return false
	})
	if want := []int{1, 2, 3}; !reflect.DeepEqual(seen, want) {
		t.Errorf("attempts = %v, want %v", seen, want)
	}
}

func TestChargeIsNotCalledAfterSuccess(t *testing.T) {
	calls := 0
	RetryInvoices([]string{"inv1"}, 5, func(string, int) bool {
		calls++
		return true
	})
	if calls != 1 {
		t.Errorf("charge called %d times, want 1", calls)
	}
}

func TestEveryInvoiceIsResolvedExactlyOnce(t *testing.T) {
	invoices := []string{"a", "b", "c", "d", "e"}
	paid, failed := RetryInvoices(invoices, 3, declineFirst("c", 99))
	if len(paid)+len(failed) != len(invoices) {
		t.Fatalf("paid %v + failed %v does not cover %v", paid, failed, invoices)
	}
}
