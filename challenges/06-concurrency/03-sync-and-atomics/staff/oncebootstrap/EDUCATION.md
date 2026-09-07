# Once Bootstrap

## Intuition

`sync.Once` guarantees the function body runs exactly once for the lifetime of the process. That is the right tool when initialisation cannot fail — registering a metric, compiling a regexp, building a table. It is the wrong tool the moment the body can return an error, because `Once` has no way to express "that attempt did not count".

Here the first caller dials during the deploy window, fails, and stores the error. Every later caller finds `Once` already done and gets that stored error back without dialling. The config service recovers; this process does not, until it is restarted.

The shape that supports retry is an ordinary mutex-guarded lazy init: take the lock, return the value if it is already there, otherwise dial, and publish *only on success*. The lock also collapses the herd — while one caller is dialling, the others wait rather than piling onto the upstream.

## Approach

1. Take `b.mu` and defer the unlock.
2. If `b.client` is already set, return it.
3. Dial; on error return it without storing anything.
4. On success store the client and return it.

## Solution

```go
b.mu.Lock()
defer b.mu.Unlock()

if b.client != nil {
	return b.client, nil
}

c, err := dial()
if err != nil {
	return nil, err
}
b.client = c
return c, nil
```

## Walkthrough

- `TestSuccessfulBootstrapIsShared` passes with the bug — when the first dial succeeds, `Once` is exactly right.
- `TestFailedBootstrapIsRetried` is the smallest discriminator: two failures then a success, with the dial count pinned at 3.
- `TestHerdAfterAnOutageDialsOnce` runs the real-world sequence — an outage wave followed by a recovery wave — and asserts `callers + 1` dials: the failures are retried, the success is not.
- Holding the lock across `dial` is deliberate: it serialises the retries so the recovering service sees one dial, not 128.
- `go test -race` covers the publication edge: without the mutex, readers of `b.client` would race with the writer.

## Pitfalls

- `sync.Once` around fallible initialisation — the defect here.
- Storing the error and returning it forever: the same defect written by hand.
- Resetting the `Once` by assigning a fresh one (`b.once = sync.Once{}`) — racy, and it can reset a `Once` another goroutine is inside.
- Dropping the lock before publishing the client: two callers then dial and one connection is silently orphaned.
