# Receipt Tee Split

**Level:** middle
**Topic:** 06-concurrency → 05-patterns-and-pitfalls

## Context

Every point-of-sale receipt has two readers: the compliance archive, which must keep all of them, and the revenue analytics job, which scores them. Copying the stream twice would double the read from the till, so the register uses a tee stage — one source, two outputs, and no receipt released until both consumers have taken it.

## Task

Implement the stubbed function in [receiptteesplit.go](receiptteesplit.go) so that:

1. Push each receipt through a source channel into a tee stage with two outputs.
2. The tee delivers every receipt to **both** outputs before reading the next one.
3. One consumer applies `archive`, the other applies `score`; both collect in receipt order.
4. Closing `done` stops the source, the tee, and both consumers, with no goroutine left blocked.
5. Return two empty (non-nil) slices when there is nothing to split.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  SplitReceipts(open done, ["r1" "r2"], archive, score)
Output: ["arch:r1" "arch:r2"], ["score:r1" "score:r2"]
```

**Example 2:**

```
Input:  SplitReceipts(open done, nil, archive, score)
Output: [], []
```

**Example 3:**

```
Input:  SplitReceipts(closed done, ["r1"], archive, score)
Output: [], []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Tee stage | Loop twice per value with a `select` over both outputs, setting each local variable to `nil` once it has been used. |
| 2 | Nil channel in select | A `nil` channel case blocks forever, which is exactly how you disable the arm you already took. |
| 3 | or-done | Every send and receive pairs with `case <-done:` so a shutdown can never strand a goroutine. |
| 4 | Ownership of close | The goroutine that writes a channel is the one that closes it — here, `defer close(out1); defer close(out2)` in the tee. |

## Hint

```go
a, b := out1, out2
for i := 0; i < 2; i++ {
    select {
    case <-done:
        return
    case a <- r:
        a = nil
    case b <- r:
        b = nil
    }
}
```

## Validate

```bash
make verify
```
