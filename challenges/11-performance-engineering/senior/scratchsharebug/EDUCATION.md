# Two Requests Get Each Other's Labels

## Intuition

`r.scratch` belongs to the `Renderer`, and the `Renderer` is shared. Reslicing it to zero length does not make it private — every concurrent call appends into the same array, so one goroutine's bytes land in another's result. This is a data race as well as a correctness bug: `-race` flags it immediately.

## Approach

1. Give each call its own buffer.
2. A small fixed-size local array keeps it allocation-free, because it does not escape.

## Solution

```go
var local [32]byte
buf := local[:0]
```

`buf := make([]byte, 0, 32)` is equally correct; whether it allocates depends on escape analysis, and here the buffer is consumed by `string(buf)` before returning, so it usually does not.

## Walkthrough

Two goroutines entering `Label` both take `r.scratch[:0]` — the same pointer — and both append. One writes `req-4` while the other writes `req-41` over the top of it, and the result is whatever the interleaving produced. Sequentially there is only ever one writer, so every single-threaded test passes and the documented "safe for concurrent use" claim goes unchallenged until production.

## Pitfalls

- Adding a mutex, which restores correctness and destroys the concurrency the pool of workers was for.
- Keeping the shared field and copying the result — the race is in the append, not in the return.
- `sync.Pool` for a 32-byte buffer: the pool bookkeeping costs more than the buffer.
