# In-flight Leak

## Intuition

The happy path removes the id; the error path returns early and skips it. The entry then describes a request that finished long ago, and it does so forever.

This leak is unusual in that it corrupts behaviour before it exhausts memory. That id is now permanently "in flight", so every future attempt at it is rejected as a duplicate — the customer whose payment was declined can never retry it. Meanwhile the map grows by one entry per failed request, and a long-lived process handling millions a day eventually dies of it, taking every in-flight request with it.

`defer` is the fix because it is registered at one point and runs on *every* exit: the success return, the error return, and a panic unwinding through the frame.

## Approach

1. Register the removal with `defer`, immediately after the id has been inserted.
2. Return `process()`'s result directly.

## Solution

```go
defer func() {
	t.mu.Lock()
	delete(t.inflight, id)
	t.mu.Unlock()
}()

return process()
```

## Walkthrough

- `TestSequentialRequestsAreNotDuplicates` and `TestConcurrentDuplicateIsRejected` pass with the bug — the duplicate detection itself was never broken.
- `TestFailedRequestIsRetryable` is the discriminator, and it asserts both symptoms: the map is not empty, and the retry is refused.
- `TestPanickingRequestIsRetryable` rules out the half-fix of adding a second `delete` before the error return — only `defer` survives a panic.
- `TestFailuresDoNotGrowTheMap` states the resource ceiling with 100_000 failed requests.
- `TestConcurrentMixedOutcomes` keeps the accounting exact under 5_000 concurrent requests with mixed outcomes.
- The `defer` takes the mutex itself: the insert released it before calling `process`, so the cleanup must re-acquire it rather than assume it is held.

## Pitfalls

- Cleanup on the success path only — the defect here.
- Duplicating the `delete` before each `return`: correct until the next return is added, and still wrong for panics.
- Holding the mutex across `process()`: no leak, and every request in the process is serialised behind one payment.
- Deleting before `process` returns: the duplicate window closes early and the retry storm gets through.
