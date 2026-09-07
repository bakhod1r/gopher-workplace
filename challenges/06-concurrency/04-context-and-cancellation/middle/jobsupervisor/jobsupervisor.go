// Package jobsupervisor — Gopher Workplace challenge.
package jobsupervisor

import (
	"context"
)

// Job is one task of the nightly close, run concurrently with its siblings.
type Job struct {
	Name string
	Run  func(ctx context.Context) error
}

// SuperviseNightlyClose runs every job of the nightly close at once and abandons
// the whole run as soon as one of them fails. The nightly close is atomic from
// the finance team's point of view: if the currency-rate job dies, the invoices
// built from those rates are worthless, so the siblings are cancelled rather
// than left to produce numbers nobody may use.
//
// It returns the name of the job that failed first together with its error, or
// ("", nil) when every job finished. Errors reported by jobs that merely
// noticed the cancellation are discarded — only the original failure is the
// story. If the run context is already finished no job is started.
//
// Examples:
//
//	SuperviseNightlyClose(ctx, [rates, invoices])          => "", nil
//	SuperviseNightlyClose(ctx, [rates(fails), invoices])   => "rates", the rates error
//	SuperviseNightlyClose(cancelled ctx, jobs)             => "", context.Canceled
func SuperviseNightlyClose(ctx context.Context, jobs []Job) (string, error) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
