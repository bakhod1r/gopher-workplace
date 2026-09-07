# Event Topic Fan-Out

## Intuition

The rule this puzzle teaches is worth memorising in its general form: **never call unknown code while holding a lock.**

A handler belongs to whoever registered it. You do not know how long it runs, whether it blocks on a channel, or whether it calls back into the very structure you are iterating. Hold the topic's lock across delivery and each of those turns into a distinct failure — a stall for everyone, a deadlock for the whole bus, or a self-deadlock the moment a handler calls `Subscribe`, because Go's mutexes are not reentrant and never will be.

The remedy is small: copy the handler set under the lock, release, then call. The copy costs one slice allocation per publish, and it buys immunity from every one of those failure modes. What you give up is a precise definition of "current subscribers" — a handler registered halfway through a publish may or may not see that message. That is the right trade, and it is why subscriptions are set up before traffic starts.

## Approach

1. `NewTopic`: `&Topic{subs: make(map[int64]func(string))}`.
2. `Subscribe`: reject `nil`; `id := t.nextID.Add(1)` (outside the lock is fine — the counter is atomic and ids need not be gapless); `Lock`, insert, `Unlock`; return the id.
3. `Unsubscribe`: `Lock`/`defer Unlock`; if the id is absent return `false`; `delete` and return `true`.
4. `Publish`: `RLock`; build `handlers` with `make([]func(string), 0, len(t.subs))` and append each value; `RUnlock`. Then `published.Add(1)`, loop calling `fn(msg)` and `delivered.Add(1)`, and return `len(handlers)`.

## Solution

```go
func NewTopic() *Topic {
	return &Topic{subs: make(map[int64]func(string))}
}

func (t *Topic) Subscribe(fn func(string)) int64 {
	if fn == nil {
		return 0
	}
	id := t.nextID.Add(1)
	t.mu.Lock()
	defer t.mu.Unlock()
	t.subs[id] = fn
	return id
}

func (t *Topic) Unsubscribe(id int64) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, ok := t.subs[id]; !ok {
		return false
	}
	delete(t.subs, id)
	return true
}

func (t *Topic) Publish(msg string) int {
	t.mu.RLock()
	handlers := make([]func(string), 0, len(t.subs))
	for _, fn := range t.subs {
		handlers = append(handlers, fn)
	}
	t.mu.RUnlock()

	t.published.Add(1)
	for _, fn := range handlers {
		fn(msg)
		t.delivered.Add(1)
	}
	return len(handlers)
}
```

## Walkthrough

`TestTopicHandlerMaySubscribe` is the test that fails outright on the natural wrong answer. A handler calls `tp.Subscribe` and `tp.Subscribers()` while it is being invoked:

- With the snapshot, `Publish` has already released the read lock, so the handler's `Lock` is uncontended. It registers a second subscriber, the first publish still reports 1, and the *next* publish reports 2.
- Deliver inside `t.mu.RLock()` instead and the handler's `Subscribe` blocks forever waiting for a write lock that the publisher — currently inside the handler — will never release. It is not a slow test; it is a hang, exactly as it would be in production.

`TestTopicConcurrentPublish` runs sixteen publishers over eight subscribers. Every publish must report exactly 8 and the total handler runs must be 3,840. Because publishers only take the *read* lock, all sixteen build their snapshots concurrently — the fan-out scales, which is the entire justification for `RWMutex` here.

`TestTopicChurnDuringPublish` layers churn on top: eight goroutines subscribing and unsubscribing while eight publish. The stable subscriber must run exactly once per publish, and that holds because each publish's snapshot is taken atomically under the read lock — a subscriber cannot be half-present.

## Pitfalls

- **Running handlers under the lock.** Deadlocks on any reentrant handler, and blocks all publishing behind the slowest one. This is the bug the reentrancy test exists to catch.
- **Assuming `RLock` is reentrant.** It is not: a second `RLock` while a writer is queued will block, so even "just reading" from a handler can deadlock.
- **Ranging the map directly in the delivery loop** without copying. Concurrent `Subscribe` mutates the map mid-range — a data race and, in the worst case, a runtime map fault.
- **Reusing subscription ids** (for example `len(subs)+1`). After an unsubscribe the id is handed out again, and a stale `Unsubscribe` call silently removes an unrelated subscriber. An atomic counter never repeats.
- **Taking `Lock` in `Publish`.** Correct but pointless — publishers no longer run concurrently, and the read lock is the whole reason to use an `RWMutex`.
- **Counting `delivered` before calling the handler**, or counting the snapshot length instead of actual invocations. The metric then lies about a handler that panicked.
- **Depending on delivery order.** Map iteration order is randomised by design; if order matters, keep a slice.
