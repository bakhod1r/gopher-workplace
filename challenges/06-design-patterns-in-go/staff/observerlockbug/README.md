# Notifying Under the Lock

**Level:** staff  
**Topic:** 12-design-patterns-in-go — observer

## Context

Observers are allowed to call back into the subject: a watcher that attaches a
follow-up on the first event, a handler that publishes a derived event. Since the
subject was made concurrency-safe, any observer that does either wedges the process —
the goroutine sits in `sync.Mutex.Lock` forever, and every later `Notify` and
`Attach` queues behind it.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[observerlockbug.go](observerlockbug.go). Find it and fix it.

No observer may run while the subject's lock is held. Delivery still goes to the
observers attached when `Notify` was called, in attachment order — an observer
attached during the delivery receives the *next* event.

The graded test runs **under the race detector** (`make test` passes `-race`) and
includes concurrent `Notify` and `Attach`; a deadlocked `Notify` fails on a
one-second deadline rather than hanging.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
s.Attach(ObserverFunc(func(string) { s.Attach(later) }))
s.Notify("x")

Want: returns; Count() == 2
Got:  blocks forever in Attach
```

**Example 2:**

```
s.Attach(ObserverFunc(func(string) { seen = s.Count() }))
s.Notify("x")

Want: seen == 1
Got:  deadlock — Count needs the same lock
```

**Example 3:**

```
8 goroutines calling Notify while one attaches observers
Output: completes, race-clean
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Observer pattern** | The subject calls out to code it does not control, and that code may call back in. |
| 2 | **Lock scope** | Hold a lock for the state access, not for the callback: "don't call unknown code with a lock held". |
| 3 | **Non-reentrant mutexes** | `sync.Mutex` is not reentrant — the same goroutine locking twice deadlocks itself. |
| 4 | **Snapshot iteration** | Copying the slice under the lock gives a stable, race-free view to iterate outside it. |
| 5 | **Delivery semantics** | The snapshot also defines "observers attached during delivery wait for the next event". |
| 6 | **Deadline-guarded tests** | Testing a deadlock needs a timeout, or the test binary hangs instead of failing. |

## Hint

The lock protects the slice. The observers are not the slice.

## Validate

```bash
make verify
```
