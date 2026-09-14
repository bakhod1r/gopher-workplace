# Build Artifact Mirror Race

**Level:** middle
**Topic:** 05-concurrency → 05-patterns-and-pitfalls

## Context

CI pulls the toolchain tarball from whichever mirror answers first. Mirrors go stale, get rate-limited, or simply hang, so the fetcher races several of them — but the runner has a small outbound connection budget, so it cannot open one connection per mirror. The first complete copy wins and everything else is cancelled on the spot.

## Task

Implement the stubbed function in [mirrordownload.go](mirrordownload.go) so that:

1. Race the mirrors, but keep at most `limit` downloads in flight (a value below 1 means 1).
2. The first mirror that returns without error wins; cancel the shared context so slow mirrors stop and queued mirrors never start.
3. Return `ctx.Err()` with a zero copy when the caller's context is already finished.
4. Return `ErrAllMirrorsFailed` when no mirror served the artifact, including when no mirror is configured.
5. Leave no goroutine running when the function returns.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  FetchArtifact(live ctx, "go.tar", ["slow-a" "ok-b"], 2, fetch)
Output: {Mirror:"ok-b" Bytes:40}, nil
```

**Example 2:**

```
Input:  FetchArtifact(live ctx, "go.tar", ["dead-a" "dead-b"], 2, fetch)
Output: {}, ErrAllMirrorsFailed
```

**Example 3:**

```
Input:  FetchArtifact(cancelled ctx, "go.tar", ["ok-a"], 2, fetch)
Output: {}, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | First-success race | The winner is whoever sends first; everybody else must be cancelled, not merely ignored. |
| 2 | Cancel-aware acquire | In a race the slot must be taken *inside* the goroutine with `select { case sem <- …: case <-ctx.Done(): return }`, or queued mirrors would start after the race is over. |
| 3 | Buffered result channel | Capacity `len(mirrors)` means a late winner's send never blocks, so no goroutine leaks. |
| 4 | Wait then close | `wg.Wait(); close(results)` lets the caller read the winner — or detect "nobody won" — with a plain receive. |

## Hint

Unlike a bounded worker pool, here the acquire cannot happen before `go`: the losers must be able to give up while still queued.

## Validate

```bash
make verify
```
