package paymentsettle

import (
	"errors"
	"sync/atomic"
	"testing"
)

var errDeclined = errors.New("card declined")

// processor declines any charge that is not strictly positive.
func processor(calls *int64) func(Charge) error {
	return func(ch Charge) error {
		atomic.AddInt64(calls, 1)
		if ch.Amount <= 0 {
			return errDeclined
		}
		return nil
	}
}

func TestSettleCharges(t *testing.T) {
	cases := []struct {
		name         string
		charges      []Charge
		wantCleared  int
		wantDeclined int
	}{
		{"all_cleared", []Charge{{"ch_1", 500}, {"ch_2", 250}}, 750, 0},
		{"one_declined", []Charge{{"ch_1", 500}, {"ch_2", 0}}, 500, 1},
		{"all_declined", []Charge{{"ch_1", 0}, {"ch_2", -100}}, 0, 2},
		{"single_charge", []Charge{{"ch_1", 1}}, 1, 0},
		{"many_small_charges", func() []Charge {
			out := make([]Charge, 200)
			for i := range out {
				out[i] = Charge{ID: "ch", Amount: 3}
			}
			return out
		}(), 600, 0},
		{"no_charges", nil, 0, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			cleared, declined := SettleCharges(tc.charges, processor(&calls))
			if cleared != tc.wantCleared {
				t.Errorf("cleared = %d, want %d", cleared, tc.wantCleared)
			}
			if declined != tc.wantDeclined {
				t.Errorf("declined = %d, want %d", declined, tc.wantDeclined)
			}
			if calls != int64(len(tc.charges)) {
				t.Errorf("settle called %d times, want %d", calls, len(tc.charges))
			}
		})
	}
}
