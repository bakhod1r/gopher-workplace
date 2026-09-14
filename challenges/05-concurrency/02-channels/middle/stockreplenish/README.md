# Replenishment Pipeline

**Level:** middle
**Topic:** 05-concurrency → 02-channels

## Context

Replenishment enriches each SKU through a series of steps — normalise the code, attach the vendor, apply the reorder rule — and the steps are configured per warehouse. Running them as a chain of goroutines lets step 2 work on one SKU while step 1 already pulls the next.

## Task

Implement the stubbed function in [stockreplenish.go](stockreplenish.go) so that:

1. Each stage runs in its own goroutine, connected to the next by a channel.
2. Stages are applied left to right and the SKU order is preserved end to end.
3. Closing `skus` closes every channel down the chain, ending with the returned one.
4. With no stages, the SKUs are forwarded unchanged on a channel the function owns — never the caller's input channel.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  skus: a,b stages: ToUpper
Output: A B
```

**Example 2:**

```
Input:  skus: a stages: ToUpper then prefix "x"
Output: xA
```

**Example 3:**

```
Input:  skus: a,b stages: (none)
Output: a b
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Pipeline stage shape | `func(<-chan T) <-chan T` — take a channel, return a new one, own the close. Every stage is the same shape, so they compose. |
| 2 | Close propagation | `range` ends when the upstream closes; `defer close(out)` passes that end-of-stream one link further down. |
| 3 | Directional return | Returning `<-chan string` stops the caller from sending or closing what it does not own. |
| 4 | Ownership vs. aliasing | Returning the input channel directly would hand the caller a channel *it* already closes — same values, wrong owner. |

## Hint

Write one helper `applyStage(in <-chan string, stage func(string) string) <-chan string`, then fold it over `stages`. For the empty case, run one identity stage so the returned channel is still yours.

## Validate

```bash
make verify
```
