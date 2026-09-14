# Unsubscribing

## Intuition

"Remove this observer" is ambiguous the moment the same observer can subscribe
twice, and impossible in general because interface values holding uncomparable
types panic on `==`. Returning a handle sidesteps both: the subject names each
registration, and the handle carries that name.

Delivery order still has to be attachment order, so the subject keeps an ordered
list of ids alongside the observers. Cancelling removes the id from the order and
the observer from the map, which is what actually releases the reference.

## Approach

1. Store `next int`, `obs map[int]Observer`, and `order []int`.
2. `Subscribe`: return an already-cancelled handle for a nil observer; otherwise
   take an id, record it in both structures, and return a handle closing over it.
3. `Cancel`: delete from the map and drop the id from `order`; deleting a missing
   key is a no-op, so it is idempotent for free.
4. `Notify`: walk `order`, look each id up, call it.

## Solution

```go
type Subject struct {
	next  int
	obs   map[int]Observer
	order []int
}

func NewSubject() *Subject {
	return &Subject{obs: make(map[int]Observer)}
}

type subscription struct {
	s  *Subject
	id int
}

func (sub subscription) Cancel() {
	if sub.s == nil {
		return
	}
	if _, ok := sub.s.obs[sub.id]; !ok {
		return
	}
	delete(sub.s.obs, sub.id)
	sub.s.order = slices.DeleteFunc(sub.s.order, func(id int) bool { return id == sub.id })
}

func (s *Subject) Subscribe(o Observer) Subscription {
	if o == nil {
		return subscription{}
	}
	s.next++
	id := s.next
	s.obs[id] = o
	s.order = append(s.order, id)
	return subscription{s: s, id: id}
}

func (s *Subject) Count() int { return len(s.obs) }

func (s *Subject) Notify(event string) {
	for _, id := range s.order {
		if o, ok := s.obs[id]; ok {
			o.OnEvent(event)
		}
	}
}
```

## Walkthrough

Subscribing the same `*recorder` twice creates ids 1 and 2 pointing at one object.
`first.Cancel()` deletes id 1 only, so `Notify` still finds id 2 and the recorder
receives exactly one event — the behaviour a value-based removal could not express.

The nil case returns a `subscription` with a nil subject, so `Cancel` returns
immediately. That keeps the caller's `defer sub.Cancel()` safe without a nil check.

## Pitfalls

- Removing by value with `slices.Index(observers, o)`: panics on uncomparable
  observers, and cancels the wrong one when an observer subscribed twice.
- Marking a slot as cancelled (`obs[i] = nil`) instead of deleting it — `Count`
  drifts, and the slice grows without bound.
- Keeping the observer in the map so "the handle stays valid": that is the leak.
- Ranging the map in `Notify`, losing the specified order.
- Making `Cancel` panic or misbehave on a second call, which breaks `defer` patterns.
- Storing the index in the handle and then removing entries, so every other handle
  now points at the wrong subscriber.
