# Notifying Observers

## Intuition

The observer pattern is a list plus a loop. What makes it valuable is what the
subject *does not* know: it holds `[]Observer`, so adding a fourth listener touches
no code inside the runner.

Two small decisions carry the contract. Storing a slice fixes the delivery order to
attachment order. Rejecting nil at `Attach` means `Notify` never has to check.

## Approach

1. `ObserverFunc.OnEvent` calls the receiver; `Recorder.OnEvent` appends.
2. `Attach` returns early on nil, otherwise appends.
3. `Count` reports `len`.
4. `Notify` ranges and calls `OnEvent`.

## Solution

```go
func (f ObserverFunc) OnEvent(event string) { f(event) }

func (r *Recorder) OnEvent(event string) {
	r.Events = append(r.Events, event)
}

func (s *Subject) Attach(o Observer) {
	if o == nil {
		return
	}
	s.observers = append(s.observers, o)
}

func (s *Subject) Count() int { return len(s.observers) }

func (s *Subject) Notify(event string) {
	for _, o := range s.observers {
		o.OnEvent(event)
	}
}
```

## Walkthrough

`var s Subject` starts with a nil slice; `append` allocates on the first `Attach`,
so no constructor is needed. `Notify` on an empty subject ranges over nothing and
returns — which is why publishing with no listeners is a no-op rather than a panic.

Attaching the same `*Recorder` twice puts two entries in the slice, so one `Notify`
appends two events. That falls out of using a slice rather than a set, and it is the
behaviour the tests pin down: the subject does not deduplicate.

## Pitfalls

- Storing observers in a `map[Observer]bool`: iteration order becomes random, and
  attaching twice silently collapses to once.
- Skipping the nil check and panicking inside `Notify`, far from the `Attach` that
  caused it.
- Value receivers on `Subject`, so `Attach` appends to a copy and nothing is ever
  registered.
- Notifying in reverse order by iterating backwards — the order is observable and
  specified.
- Having `Notify` remove observers, or `Attach` deliver past events; both are
  different patterns with different contracts.
