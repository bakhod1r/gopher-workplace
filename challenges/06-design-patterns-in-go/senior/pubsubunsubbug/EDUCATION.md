# The Subscriber That Wouldn't Leave

## The bug

`Unsubscribe` removes the subscription from a **local** slice header and never
writes it back:

```go
subs := b.subs[s.topic]          // a copy of the header
for i, other := range subs {
	if other == s {
		subs = append(subs[:i], subs[i+1:]...)   // local header shortened
		break
	}
}
if len(subs) == 0 {
	delete(b.subs, s.topic)
}
// b.subs[s.topic] never updated
```

`subs` and `b.subs[s.topic]` share one backing array. The `append` shifts the
tail down *inside that array* — so the broker's own slice, whose length is still
the old one, now reads `[a, c, c]` where it used to read `[a, b, c]`.

## Why it looks correct

The idiom is the canonical one. `append(s[:i], s[i+1:]...)` is what every
"delete from a slice" answer shows, the loop finds the right element, and there
is even tidy-up code for the empty case. The `delete` on the map key makes it
look like the author thought about retention.

And it half works. With a single subscriber, `append(subs[:0], subs[1:]...)`
leaves `len(subs) == 0`, the map key is deleted, and every single-subscriber test
passes — which is exactly why staging was clean. The damage needs two subscribers
before it appears.

## The fix

Store the new header back, and delete the key only when the topic is really
empty:

```go
subs := b.subs[s.topic]
for i, other := range subs {
	if other == s {
		subs = slices.Delete(subs, i, i+1)
		break
	}
}
if len(subs) == 0 {
	delete(b.subs, s.topic)
} else {
	b.subs[s.topic] = subs
}
s.once.Do(func() { close(s.C) })
```

`slices.Delete` is the same operation with the intent spelled out — and, like
`append`, it is only meaningful if you keep what it returns.

## Walkthrough

Three subscribers, `b` unsubscribes. The array becomes `[a, c, c]`; the broker's
header still has length 3. `Publish` therefore delivers to `a`, `c`, and `c`
again: `TestUnsubscribeOneOfMany` sees 3 deliveries instead of 2, and
`TestUnsubscribeKeepsOrder` finds two messages queued for `third`. A duplicate
delivery in a payments feed is not a cosmetic bug.

Now unsubscribe both of two subscribers. After `a` leaves, the broker holds
`[b, b]`. When `b` leaves, the loop matches at index 0, the local header shrinks
to length 1 — so the map key survives — and the broker still holds `[b, b]` with
`b`'s channel now closed. The next `Publish` sends on that closed channel and the
process dies. That is the panic from the incident report, and
`TestUnsubscribeEveryoneEmptiesTheTopic` reproduces it.

`TestBrokerDoesNotRetainUnsubscribed` covers the other half: 1000
subscribe/unsubscribe cycles must leave the topic key gone, not a map entry
holding a slice of dead subscriptions.

## Pitfalls

- Writing `b.subs[s.topic] = subs` but keeping the `delete` in an `if` that also
  runs — deleting the key *and* assigning is order-dependent; assign only in the
  non-empty branch.
- `slices.Delete` without assigning the result: identical bug, newer function.
- Nil-ing the slot (`subs[i] = nil`) instead of removing it: `Count` and
  `Retained` stay wrong, and `Publish` now dereferences a nil `*Sub`.
- Closing the channel *before* taking the lock, so a concurrent `Publish` can
  still be inside its send.
- Dropping `s.once` and closing directly, which turns a second `Unsubscribe`, or
  an `Unsubscribe` after `Close`, into a double-close panic.
- Rebuilding the slice with `append([]*Sub{}, ...)` on every unsubscribe: correct,
  but it allocates per churned connection — the thing this broker does most.
- Leaving the empty topic key in the map "because it might come back": in a
  process where topic names are per-connection identifiers, that is unbounded
  growth.
