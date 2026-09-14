# Typed Events

**Level:** junior  
**Topic:** 06-design-patterns-in-go — observer

## Context

The job runner publishes several kinds of event. A string would force every observer
to parse it; typed events carry their data — the failure reason, the job id — and let
each observer pick out the ones it handles and ignore the rest.

## Task

Implement the stub(s) in [observertyped.go](observertyped.go):

1. Implement `FailureWatcher.OnEvent`, recording the reason from `JobFailed` events
   and **ignoring** every other type.
2. Implement `TopicCounter.OnEvent`, counting events by topic and allocating its map
   on first use, so the zero value works.
3. Implement `Publish` (a nil event is not delivered at all) and `PublishAll`
   (publishes each event in order, skipping nils).

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
w := &FailureWatcher{}
w.OnEvent(JobFailed{ID: "7", Reason: "timeout"})
w.OnEvent(JobStarted{ID: "8"})
Output: w.Reasons == ["timeout"]
```

**Example 2:**

```
var c TopicCounter
c.OnEvent(JobStarted{ID: "1"})
Output: c.Counts["job.started"] == 1
```

**Example 3:**

```
s.PublishAll(JobStarted{}, nil, JobFailed{})
Output: two events delivered, the nil skipped
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Observer pattern** | Typed events let each observer select what it handles without the subject filtering for it. |
| 2 | **Type assertions** | `e.(JobFailed)` with the comma-ok form is how an observer picks its events without panicking on the others. |
| 3 | **Type switches** | An alternative when an observer handles several types; either is fine here. |
| 4 | **Nil maps** | Reading a nil map works, writing panics — so `TopicCounter` must allocate before the first write. |
| 5 | **Nil interface values** | A nil `Event` has no `Topic()` to call, so it is filtered at the subject. |
| 6 | **Interface method sets** | The events use value receivers, so `JobFailed{…}` satisfies `Event` without a pointer. |

## Hint

`FailureWatcher` needs the comma-ok form; the bare assertion panics on a `JobStarted`.

## Validate

```bash
make verify
```
