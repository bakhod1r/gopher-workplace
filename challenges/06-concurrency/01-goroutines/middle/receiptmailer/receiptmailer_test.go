package receiptmailer

import (
	"errors"
	"strings"
	"sync/atomic"
	"testing"
)

var errBounced = errors.New("mailbox unavailable")

// mailer bounces every order whose name ends in "-bad".
func mailer(calls *int64) func(string) error {
	return func(order string) error {
		atomic.AddInt64(calls, 1)
		if strings.HasSuffix(order, "-bad") {
			return errors.New(order + ": " + errBounced.Error())
		}
		return nil
	}
}

func TestMailReceipts(t *testing.T) {
	cases := []struct {
		name     string
		orders   []string
		wantLine []string // error lines, in order; empty means nil error
	}{
		{"all_delivered", []string{"ord-1", "ord-2", "ord-3"}, nil},
		{"middle_bounces", []string{"ord-1", "ord-2-bad", "ord-3"},
			[]string{"ord-2-bad: mailbox unavailable"}},
		{"first_and_last_bounce", []string{"a-bad", "ord-2", "z-bad"},
			[]string{"a-bad: mailbox unavailable", "z-bad: mailbox unavailable"}},
		{"every_order_bounces", []string{"x-bad", "y-bad"},
			[]string{"x-bad: mailbox unavailable", "y-bad: mailbox unavailable"}},
		{"single_bounce", []string{"solo-bad"}, []string{"solo-bad: mailbox unavailable"}},
		{"no_orders", nil, nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			err := MailReceipts(tc.orders, mailer(&calls))
			if len(tc.wantLine) == 0 {
				if err != nil {
					t.Fatalf("MailReceipts(%v) = %v, want nil", tc.orders, err)
				}
			} else {
				if err == nil {
					t.Fatalf("MailReceipts(%v) = nil, want %v", tc.orders, tc.wantLine)
				}
				got := strings.Split(err.Error(), "\n")
				if len(got) != len(tc.wantLine) {
					t.Fatalf("error lines = %q, want %q", got, tc.wantLine)
				}
				for i := range got {
					if got[i] != tc.wantLine[i] {
						t.Fatalf("error line %d = %q, want %q", i, got[i], tc.wantLine[i])
					}
				}
			}
			if calls != int64(len(tc.orders)) {
				t.Errorf("mail called %d times, want %d", calls, len(tc.orders))
			}
		})
	}
}
