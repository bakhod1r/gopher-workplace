# Video Transcoder

**Level:** senior
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The transcoder renders every clip of an upload in parallel and reports the output size per clip. The manifest writer pairs each report with its clip name.

The code in [videotranscoder.go](videotranscoder.go) compiles, reads plausibly, and is wrong: every report names the same clip. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `TranscodeClips` so that:

1. Return one report per clip, in input order, with report `i` describing clip `i`.
2. No two goroutines may share a mutable variable without synchronisation.
3. The fan-out stays concurrent — the fix is not to serialise it.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
TranscodeClips([]string{"aa", "b"}, length) => [{aa 2} {b 1}]
```

**Example 2:**

```
TranscodeClips([]string{"x"}, length)       => [{x 1}]
```

**Example 3:**

```
TranscodeClips(nil, length)                 => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Sharing by reference** | A single struct declared outside the loop is one memory location that every goroutine reads and writes. |
| 2 | **Per-iteration state** | State a goroutine owns must be created per iteration, or passed in as an argument. |
| 3 | **Data race** | Concurrent read/write of the same struct field is a race, whatever the values happen to be. |
| 4 | **Struct copy semantics** | `reports[i] = current` copies the struct — but it copies whatever it holds *at that instant*. |

## Hint

Trace the value of the shared struct at the moment the last goroutine reads it, after the loop has run all the way through.

## Validate

```bash
make verify
go test -race ./...
```
