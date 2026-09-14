# One-Shot and Conditional Observers

## Intuition

Three registration kinds, one list. Each entry carries the observer plus the rule
that decides whether it survives the current event. `Notify` then has two phases:
work out the surviving list, and deliver.

Doing it in that order is what makes re-entrancy safe. If a one-shot publishes from
inside its own handler, the second `Notify` sees a list that no longer contains it —
because the list was updated before delivery began, not after.

## Approach

1. Store `[]entry`, where an entry has the observer, a `once` flag and an optional predicate.
2. `Attach`/`Once`/`While` append entries differing only in those fields.
3. `Notify` walks the current entries once, deciding per entry: does the predicate
   accept, and does it survive?
4. Write the survivors back to `s.entries` **before** delivering the accepted ones.

## Solution

```go
type entry struct {
	o    Observer
	once bool
	pred func(string) bool
}

type Subject struct {
	entries []entry
}

func (s *Subject) Attach(o Observer) { s.add(entry{o: o}) }

func (s *Subject) Once(o Observer) { s.add(entry{o: o, once: true}) }

func (s *Subject) While(o Observer, pred func(string) bool) {
	s.add(entry{o: o, pred: pred})
}

func (s *Subject) add(e entry) {
	if e.o == nil {
		return
	}
	s.entries = append(s.entries, e)
}

func (s *Subject) Count() int { return len(s.entries) }

func (s *Subject) Notify(event string) {
	current := s.entries

	deliver := make([]Observer, 0, len(current))
	keep := make([]entry, 0, len(current))

	for _, e := range current {
		if e.pred != nil && !e.pred(event) {
			continue // expired, and not delivered
		}
		deliver = append(deliver, e.o)
		if !e.once {
			keep = append(keep, e)
		}
	}

	s.entries = keep

	for _, o := range deliver {
		o.OnEvent(event)
	}
}
```

## Walkthrough

`TestOnceIsDetachedBeforeDelivery`: the one-shot's handler calls `s.Notify("re-entrant")`.
By then `s.entries` is already `keep`, which excludes the one-shot, so the inner
publish finds nothing to deliver to and the recorder holds exactly `["a"]`. Had the
list been trimmed after delivery, the inner call would have re-entered the same
handler.

`While` differs from `Once` in *when* the entry dies relative to the event: the
predicate is consulted first, so the rejecting event is never delivered, while a
one-shot does receive the event that consumes it.

## Pitfalls

- Deleting entries inside the delivery loop, which skips the next observer — the
  classic index-shift bug.
- Trimming after delivery, so a re-entrant publish reaches a one-shot twice.
- Delivering the event that trips the predicate — `While` is "while true", not
  "until false inclusive".
- Calling the predicate twice per event (once to filter, once to decide survival):
  predicates may not be pure.
- Building the survivors list by mutating `s.entries` in place while the old slice is
  still being ranged.
- Forgetting that `Count` must reflect expiry immediately after `Notify` returns.
