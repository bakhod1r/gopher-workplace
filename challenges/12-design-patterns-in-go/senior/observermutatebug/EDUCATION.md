# Detaching Mid-Notify

## Intuition

The loop reads `s.observers` and `len(s.observers)` on every iteration, so a handler
that calls `Detach` changes the collection out from under it. Removing index 0 shifts
everyone down one place; the loop then increments to index 1 and lands on what used to
be index 2. The observer in between is skipped — silently, and only for the delivery
during which the detach happened.

The mirror image is an `Attach` from inside a handler: the slice grows, `len` grows,
and the loop happily delivers the current event to an observer that subscribed after
it was published.

Both are fixed by deciding the recipient set **once**, at the start of the delivery,
and then re-checking liveness per recipient — because "was attached when we started"
and "is still attached now" are different questions and both matter.

## Approach

1. Snapshot the ids of the currently attached observers.
2. For each snapshot id, find it in the live `s.ids`.
3. If it is gone, skip it; otherwise deliver through the matching live index.

## Solution

```go
func (s *Subject) Notify(event string) {
	snapshot := append([]int(nil), s.ids...)
	for _, id := range snapshot {
		for i, live := range s.ids {
			if live == id {
				s.observers[i].OnEvent(event)
				break
			}
		}
	}
}
```

With `slices` imported, the inner search is `slices.Index(s.ids, id)`.

## Walkthrough

Three observers `a, b, c` with ids `1, 2, 3`; the snapshot is `[1 2 3]`. `a` runs and
detaches itself, so the live arrays become `[2 3]`. The loop then looks up id 2, finds
it at live index 0, and delivers to `b` — the position moved, the identity did not.
The buggy index loop instead moved to index 1, which now holds `c`.

`TestDetachingAPeerBeforeItRuns` covers the other half: id 2 is absent from `s.ids` by
the time the snapshot reaches it, the inner search fails, and `b` is skipped as
required. And because the snapshot was taken up front, an `Attach` during delivery adds
an id nobody is iterating.

The inner scan makes delivery O(n²) for large subscriber lists; a
`map[int]Observer` alongside the ordered id list gives the same semantics in O(n).

## Pitfalls

- Snapshotting the observers (`append([]Observer(nil), s.observers...)`) and nothing
  else: attaches are now handled, but a detached observer still receives the event.
- Iterating backwards to "survive removals": it changes the delivery order, which is
  part of the contract.
- Collecting detach requests and applying them after `Notify`: the detached observer
  is still notified during this event, and a handler that detaches for correctness
  reasons is not honoured.
- Copying under an index loop but re-reading `len(s.observers)` in the condition.
- Assuming handlers never touch the subject — the one-shot idiom does it constantly.
