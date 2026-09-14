package batchreceiver

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestSettleBatch(t *testing.T) {
	cases := []struct {
		name     string
		payments []string
		want     []string
	}{
		{"two_payments", []string{"p1", "p2"}, []string{"P1", "P2"}},
		{"single_payment", []string{"p1"}, []string{"P1"}},
		{"no_payments", nil, nil},
		{"four_payments", []string{"a", "b", "c", "d"}, []string{"A", "B", "C", "D"}},
		{"repeated_payments", []string{"x", "x", "x"}, []string{"X", "X", "X"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := SettleBatch(tc.payments, strings.ToUpper)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("SettleBatch = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEveryPaymentGetsAReference(t *testing.T) {
	payments := make([]string, 100)
	for i := range payments {
		payments[i] = "p" + strconv.Itoa(i)
	}

	got := SettleBatch(payments, strings.ToUpper)
	if len(got) != 100 {
		t.Fatalf("len = %d, want 100", len(got))
	}
	for i, ref := range got {
		if ref == "" {
			t.Fatalf("payment %d has no settlement reference", i)
		}
		if want := strings.ToUpper(payments[i]); ref != want {
			t.Fatalf("ref[%d] = %q, want %q", i, ref, want)
		}
	}
}

func TestReferencesAreOrderedByPaymentIndex(t *testing.T) {
	payments := []string{"zulu", "alpha", "mike"}
	got := SettleBatch(payments, strings.ToUpper)
	want := []string{"ZULU", "ALPHA", "MIKE"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("SettleBatch = %v, want %v", got, want)
	}
}

func TestSettleIsCalledForEveryPayment(t *testing.T) {
	calls := make(chan string, 8)
	got := SettleBatch([]string{"a", "b", "c"}, func(p string) string {
		calls <- p
		return strings.ToUpper(p)
	})
	if len(got) != 3 {
		t.Fatalf("SettleBatch = %v, want 3 references", got)
	}
	if len(calls) != 3 {
		t.Errorf("settle called %d times, want 3", len(calls))
	}
	for _, ref := range got {
		if ref == "" {
			t.Fatalf("SettleBatch = %v, want every reference filled in", got)
		}
	}
}
