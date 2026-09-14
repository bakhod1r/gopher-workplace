# Typed Events

## Intuition

With a string event, every observer has to parse and every publisher has to format.
Typed events move that work into the type system: `JobFailed` carries its reason as a
field, and an observer that only cares about failures says so with one type assertion.

The subject stays as dumb as before. It does not route by type — it delivers
everything to everyone, and each observer decides. That keeps the subject unchanged
when a new event type appears.

## Approach

1. `FailureWatcher` uses the comma-ok assertion and returns early when it does not match.
2. `TopicCounter` allocates its map when nil, then increments `e.Topic()`.
3. `Publish` returns early on a nil event, then ranges over the observers.
4. `PublishAll` calls `Publish` per event, which inherits the nil handling.

## Solution

```go
func (w *FailureWatcher) OnEvent(e Event) {
	f, ok := e.(JobFailed)
	if !ok {
		return
	}
	w.Reasons = append(w.Reasons, f.Reason)
}

func (c *TopicCounter) OnEvent(e Event) {
	if c.Counts == nil {
		c.Counts = make(map[string]int)
	}
	c.Counts[e.Topic()]++
}

func (s *Subject) Publish(e Event) {
	if e == nil {
		return
	}
	for _, o := range s.observers {
		o.OnEvent(e)
	}
}

func (s *Subject) PublishAll(events ...Event) {
	for _, e := range events {
		s.Publish(e)
	}
}
```

## Walkthrough

`s.Publish(JobStarted{ID: "8"})` reaches both observers. `FailureWatcher`'s assertion
fails, so it returns without recording; `TopicCounter` increments `"job.started"`.
One publish, two different reactions, and the subject knew about neither.

`TopicCounter`'s lazy `make` is what lets `var c TopicCounter` work. Writing to a nil
map panics, so the allocation has to happen before the first increment — checking on
every call is cheap and keeps the zero value usable.

## Pitfalls

- `e.(JobFailed)` without the comma-ok form, which panics the whole publish loop on
  the first `JobStarted`.
- Filtering by topic string (`if e.Topic() == "job.failed"`) and then asserting anyway
  — two sources of truth for the same fact.
- Forgetting the nil-map allocation, so the zero `TopicCounter` panics on its first event.
- Letting `PublishAll` duplicate `Publish`'s nil check instead of delegating.
- Having the subject route events by type: it then needs updating for every new event.
- Comparing `e == nil` after storing a typed nil in the interface — the same trap as
  a typed-nil return from a factory.
