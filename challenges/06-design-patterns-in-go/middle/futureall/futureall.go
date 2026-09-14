// Package futureall — Gopher Workplace challenge.
package futureall

// Future is the read side of one asynchronous result. Start builds one; Get
// blocks until the work behind it finishes.
type Future struct {
	done chan struct{}
	val  int
	err  error
}

// Start runs fn in its own goroutine and returns a Future for its result.
func Start(fn func() (int, error)) *Future {
	f := &Future{done: make(chan struct{})}
	go func() {
		f.val, f.err = fn()
		close(f.done)
	}()
	return f
}

// Get blocks until the future resolves and returns its value and error. It may
// be called any number of times from any number of goroutines.
func (f *Future) Get() (int, error) {
	<-f.done
	return f.val, f.err
}

// Wait waits for every future to resolve and returns their values in the order
// the futures were given — not the order they finished — together with the
// first error by that same position.
//
// "First" means first by argument position, so the result does not depend on
// scheduling: a run where futures[2] fails before futures[0] still reports
// futures[0]'s error. When any future fails the returned slice is nil.
//
// Waiting for all of them even after seeing a failure is deliberate: the work is
// already running, and abandoning it leaks the goroutines behind it.
//
// Examples:
//
//	Wait()                                         => nil, nil
//	Wait(ok(1), ok(2))                             => [1 2], nil
//	Wait(ok(1), fail(errA), fail(errB))            => nil, errA
func Wait(futures ...*Future) ([]int, error) {
	// TODO(candidate): collect every result, then report the first failure by
	// position.
	panic("not implemented")
}

// WaitAny returns the value and error of whichever future resolves first, and
// its index. It does not wait for the others. With no futures it returns
// (-1, 0, nil).
//
// Examples:
//
//	WaitAny(slow, fast)  => 1, fastValue, nil
//	WaitAny()            => -1, 0, nil
func WaitAny(futures ...*Future) (int, int, error) {
	// TODO(candidate): report the first future to resolve, without waiting for
	// the rest.
	panic("not implemented")
}

// Collect runs every fn concurrently and returns their values in order, or the
// first error by position. It is Start plus Wait, which is how the pair is used
// in practice.
//
// Examples:
//
//	Collect(func() (int, error) { return 1, nil })  => [1], nil
func Collect(fns ...func() (int, error)) ([]int, error) {
	// TODO(candidate): start them all, then wait for them all.
	panic("not implemented")
}
