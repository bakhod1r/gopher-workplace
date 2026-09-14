// Package causechain — Gopher Workplace challenge.
package causechain

import (
	"context"
	"errors"
	"sync/atomic"
)

// ErrShutdown is the reason recorded when the supervisor tears a job down as
// part of a normal shutdown.
var ErrShutdown = errors.New("causechain: supervisor shutting down")

// Job is one supervised unit of work. Whatever ends it first is the reason the
// incident report has to show: a job killed by a quota breach and then swept up
// by the shutdown must still be reported as a quota breach.
type Job struct {
	ctx    context.Context
	cancel context.CancelCauseFunc
	last   atomic.Value // error — the most recent reason, kept for debug logs
}

// NewJob returns a job derived from parent.
func NewJob(parent context.Context) *Job {
	ctx, cancel := context.WithCancelCause(parent)
	return &Job{ctx: ctx, cancel: cancel}
}

// Context returns the job's context.
func (j *Job) Context() context.Context { return j.ctx }

// Fail ends the job with a reason.
//
// Examples:
//
//	j.Fail(errQuota); j.Cause()  => errQuota
func (j *Job) Fail(reason error) {
	j.last.Store(reason)
	j.cancel(reason)
}

// Shutdown ends the job as part of a normal shutdown.
//
// Examples:
//
//	j.Shutdown(); j.Cause()  => ErrShutdown
func (j *Job) Shutdown() {
	j.last.Store(ErrShutdown)
	j.cancel(ErrShutdown)
}

// Cause reports why the job ended — the first reason recorded, which is the one
// that actually stopped the work. It returns nil while the job is still live.
//
// Examples:
//
//	j.Fail(errQuota); j.Shutdown(); j.Cause()  => errQuota
func (j *Job) Cause() error {
	// CHANGE CODE BELOW THIS LINE
	if v := j.last.Load(); v != nil {
		return v.(error)
	}
	return context.Cause(j.ctx)
	// CHANGE CODE ABOVE THIS LINE
}

// Err reports the job's context error.
func (j *Job) Err() error { return j.ctx.Err() }
