// Package commandqueuebug — Gopher Workplace challenge.
package commandqueuebug

import "errors"

// Command is a unit of queued work. Execute performs it and reports whether it
// succeeded.
//
// Commands are NOT idempotent. Each one is a real side effect — charge a card,
// send a webhook, write a row — so running one twice is a defect, not a slowdown.
type Command interface {
	Execute() error
}

// CommandFunc adapts a function to Command.
type CommandFunc func() error

// Execute implements Command.
func (f CommandFunc) Execute() error { return f() }

// ErrEmpty is returned by Drain when it runs out of attempts with work still
// queued.
var ErrEmpty = errors.New("queue not drained")

// Queue runs commands in the order they were added, stopping at the first failure
// so that later commands never observe a half-applied predecessor. The zero Queue
// is ready to use.
type Queue struct {
	pending []Command
}

// Add appends commands to the back of the queue. Nil commands are ignored.
func (q *Queue) Add(cmds ...Command) {
	for _, c := range cmds {
		if c != nil {
			q.pending = append(q.pending, c)
		}
	}
}

// Pending reports how many commands are still queued.
func (q *Queue) Pending() int { return len(q.pending) }

// Run executes queued commands in order and reports how many it executed on this
// call, together with the error that stopped it.
//
// A command that succeeds is done: it is removed from the queue and must never be
// executed again. The first command that fails stops the run; that command and
// everything behind it stay queued, so a later Run resumes from exactly there —
// it does not restart from the front.
//
// Examples:
//
//	q.Add(ok, boom, ok)
//	q.Run()      => 1, boomErr   // the first ok is done, two remain
//	q.Pending()  => 2
//	q.Run()      => 2, nil       // resumes at boom, which now succeeds
func (q *Queue) Run() (int, error) {
	// CHANGE CODE BELOW THIS LINE
	n := 0
	for _, c := range q.pending {
		if err := c.Execute(); err != nil {
			return n, err
		}
		n++
	}
	q.pending = nil
	return n, nil
	// CHANGE CODE ABOVE THIS LINE
}

// Drain retries the queue until it empties or attempts is exhausted, and reports
// the total number of commands executed across every attempt.
//
// The error is nil once the queue is empty, the last failure if attempts ran out
// with work still queued, and ErrEmpty if attempts is not positive while work
// remains.
//
// Examples:
//
//	q.Add(failsOnce, failsOnce)
//	q.Drain(5)   => 4, nil   // each command fails once, then succeeds
func (q *Queue) Drain(attempts int) (int, error) {
	total := 0
	var last error
	for range attempts {
		if len(q.pending) == 0 {
			return total, nil
		}
		n, err := q.Run()
		total += n
		last = err
		if err == nil {
			return total, nil
		}
	}
	if len(q.pending) == 0 {
		return total, nil
	}
	if last == nil {
		last = ErrEmpty
	}
	return total, last
}
