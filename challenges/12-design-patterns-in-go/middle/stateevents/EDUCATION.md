# Transitions as Events

## Intuition

A state machine that only exposes `State()` forces everyone else to poll it. Making
each transition an event inverts that: the machine pushes a small immutable record
and stays ignorant of who consumes it. The record has to describe the *edge*, not
the node — `from`, `to`, and the event — because "it is now `running`" cannot tell an
auditor whether that was a start or a restart.

The sequence number is what turns a stream of notifications into something you can
reason about: consumers can detect gaps and order records, and because rejected
events never take a number, the counter also measures how many real transitions the
machine has performed.

The subtle half is listener lifetime. Handlers legitimately subscribe and unsubscribe
from inside a notification, so "who receives this one" must be pinned before delivery
starts. Otherwise the answer depends on map iteration order — a different answer on
every run.

## Approach

1. `New` clones the table row by row and allocates the listener map.
2. `Subscribe` rejects nil early, allocates a monotonically increasing id, stores the
   function, and returns a closure that deletes that id.
3. `Fire` looks the transition up first and returns the wrapped sentinel before
   mutating anything.
4. On success: remember `from`, assign the new state, increment `seq`, build the
   `Change`.
5. Sort the listener ids, copy the functions into a slice, then call them in order.

## Solution

```go
func New(start State, table map[State]map[Event]State) *Machine {
	m := &Machine{
		state:       start,
		transitions: make(map[State]map[Event]State, len(table)),
		listeners:   make(map[int]func(Change)),
	}
	for from, row := range table {
		m.transitions[from] = maps.Clone(row)
	}
	return m
}

func (m *Machine) State() State { return m.state }

func (m *Machine) Subscribe(fn func(Change)) (cancel func()) {
	if fn == nil {
		return func() {}
	}
	m.nextID++
	id := m.nextID
	m.listeners[id] = fn
	return func() { delete(m.listeners, id) }
}

func (m *Machine) Fire(e Event) error {
	from := m.state
	next, ok := m.transitions[from][e]
	if !ok {
		return fmt.Errorf("%w: state %q rejects event %q", ErrInvalidTransition, from, e)
	}

	m.state = next
	m.seq++
	c := Change{From: from, To: next, Event: e, Seq: m.seq}

	ids := slices.Sorted(maps.Keys(m.listeners))
	fns := make([]func(Change), 0, len(ids))
	for _, id := range ids {
		fns = append(fns, m.listeners[id])
	}
	for _, fn := range fns {
		fn(c)
	}
	return nil
}
```

Imports: `errors`, `fmt`, `maps`, `slices`.

## Walkthrough

Subscribe `a` then `b`: they take ids 1 and 2, so sorting the ids reproduces
subscription order no matter how the map lays them out.

`Fire("start")` from `idle` finds `running`. `from` is captured *before* the
assignment — that copy is the only reason the `Change` can report where the machine
came from. State becomes `running`, `seq` becomes 1, and the record
`{idle running start 1}` is built.

Delivery then works from `fns`, a copy. `a` runs and calls `cancelB`, which deletes id
2 from the map — but `fns` already holds `b`'s function, so `b` still receives this
transition. On the next `Fire`, the map has only id 1, so only `a` is notified. A
`Subscribe` from inside a listener is the mirror image: it takes id 3, which is not in
the current `fns`, so it starts at the following transition.

`Fire("stop")` from `idle` misses the table, so the function returns at the lookup:
`m.state`, `m.seq` and the listeners are all untouched, which is what
`TestSeqSkipsRejectedEvents` measures.

## Pitfalls

- Reading `m.state` after the assignment to fill `Change.From` — every record then
  reports `From == To`.
- Ranging `m.listeners` directly. Order is randomised per run, and a `Subscribe` from
  inside a listener mutates the map you are iterating.
- Snapshotting the ids but looking the function up inside the loop: a listener
  cancelled mid-notify then silently disappears from the delivery it was entitled to.
- Storing listeners in a slice and cancelling by index — every later handle shifts by
  one and cancels the wrong listener.
- Incrementing `seq` before checking the transition, which leaves gaps in the stream
  wherever an event was rejected.
- Treating a self-transition as a no-op; the audit trail then loses the retry.
- Registering a nil listener: `Subscribe(nil)` compiles fine and panics later, inside
  `Fire`, far from the call that caused it.
- Returning a nil cancel function for the nil-listener case, which makes every caller
  write a nil check.
