# Search Index Rebuild

**Level:** middle
**Topic:** 06-concurrency → 05-patterns-and-pitfalls

## Context

A search index rebuild walks the whole corpus and re-analyses every document. The analyser is CPU-hungry, so the rebuild runs with bounded parallelism, and operations wants one number at the end: how many documents and how many bytes went into the new index. Unlike an ordered result slice, that total is a single value every worker has to touch.

## Task

Implement the stubbed function in [searchreindex.go](searchreindex.go) so that:

1. Index every document with at most `limit` in flight (a value below 1 means 1).
2. Fold the per-document byte counts and the document count into one `IndexStats`, guarded by a mutex.
3. Return `ctx.Err()` with zero stats when the caller's context is already finished.
4. On the first indexing error, cancel the rebuild and return that error with zero stats.
5. Return zero stats and a nil error for an empty corpus.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  RebuildIndex(live ctx, ["a" "bb"], 2, index)
Output: {Documents:2 Bytes:30}, nil
```

**Example 2:**

```
Input:  RebuildIndex(live ctx, ["a" "bad-7" "c"], 3, index)
Output: {}, errIndex
```

**Example 3:**

```
Input:  RebuildIndex(cancelled ctx, ["a"], 2, index)
Output: {}, context.Canceled
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Shared accumulator | `stats.Bytes += n` is read-modify-write; without a lock, concurrent updates are simply lost. |
| 2 | Bounded parallelism | A buffered channel caps in-flight work and, when acquired before `go`, caps live goroutines too. |
| 3 | Critical section size | Lock around the `+=` only — never around the call to `index`, or the parallelism disappears. |
| 4 | Fail-fast with cancel | One `cancel()` under the same mutex that records the first error stops the rest of the corpus. |

## Hint

Two shared things need the mutex: the accumulator and `firstErr`. One `sync.Mutex` for both is fine — just keep the analyser call outside it.

## Validate

```bash
make verify
```
