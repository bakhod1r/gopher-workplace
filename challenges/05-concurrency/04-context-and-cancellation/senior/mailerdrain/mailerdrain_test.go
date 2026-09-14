package mailerdrain

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

var errSMTPRefused = errors.New("SMTP server refused the message")

// waitLimit bounds every wait: running out is reported as a failure, never
// left to hang.
const waitLimit = 2 * time.Second

func mails(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("mail-%d", i)
	}
	return out
}

// buffering models an SMTP client that queues the message locally and reports
// success without consulting the context.
func buffering(sent *int) SendMail {
	return func(_ context.Context, mail string) error {
		*sent++
		return nil
	}
}

func refusingAt(mail string, sent *int) SendMail {
	return func(_ context.Context, m string) error {
		*sent++
		if m == mail {
			return errSMTPRefused
		}
		return nil
	}
}

// drained reports whether the drain goroutine finished, without reading any
// further receipts: a goroutine blocked on a receipt nobody wants never gets
// to close done.
func drained(t *testing.T, done <-chan struct{}) bool {
	t.Helper()
	select {
	case <-done:
		return true
	case <-time.After(waitLimit):
		return false
	}
}

func TestDrainMailboxReceipts(t *testing.T) {
	cases := []struct {
		name         string
		mails        []string
		refuseAt     string
		wantReceipts []string
	}{
		{"whole_outbox", mails(3), "", []string{"mail-0", "mail-1", "mail-2"}},
		{"single_mail", mails(1), "", []string{"mail-0"}},
		{"empty_outbox", nil, "", nil},
		{"refused_on_the_first", mails(3), "mail-0", nil},
		{"refused_midway", mails(3), "mail-1", []string{"mail-0"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			sent := 0
			send := buffering(&sent)
			if tc.refuseAt != "" {
				send = refusingAt(tc.refuseAt, &sent)
			}

			receipts, done := DrainMailbox(ctx, tc.mails, send)

			var got []string
			for r := range receipts {
				got = append(got, r)
			}
			if len(got) != len(tc.wantReceipts) {
				t.Fatalf("receipts = %v, want %v", got, tc.wantReceipts)
			}
			for i := range got {
				if got[i] != tc.wantReceipts[i] {
					t.Errorf("receipt[%d] = %q, want %q", i, got[i], tc.wantReceipts[i])
				}
			}
			if !drained(t, done) {
				t.Error("drain goroutine did not finish after the outbox was drained")
			}
		})
	}
}

func TestDrainMailboxStopsWithTheContext(t *testing.T) {
	cases := []struct {
		name      string
		mails     []string
		readFirst int
	}{
		{"reader_leaves_immediately", mails(4), 0},
		{"reader_leaves_after_one", mails(4), 1},
		{"reader_leaves_after_two", mails(4), 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())

			sent := 0
			receipts, done := DrainMailbox(ctx, tc.mails, buffering(&sent))

			for i := 0; i < tc.readFirst; i++ {
				select {
				case <-receipts:
				case <-time.After(waitLimit):
					t.Fatalf("no receipt %d, want one", i)
				}
			}

			// The reader gives up and cancels; the drain goroutine must finish.
			cancel()
			if !drained(t, done) {
				t.Fatal("drain goroutine outlived its cancelled context — it is blocked publishing a receipt nobody will read")
			}
		})
	}
}
