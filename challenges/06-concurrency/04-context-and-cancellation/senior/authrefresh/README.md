# Deregistered but Still Running

**Level:** senior
**Topic:** 06-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Each tenant gets a background loop that refreshes its OAuth token, registered in a map so it can be stopped when the tenant is offboarded. `Running()` drops to zero as tenants leave — and the token endpoint still sees traffic for every tenant that ever signed up.

The code in [authrefresh.go](authrefresh.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `(*Refresher).Stop` so that:

1. `Stop` ends the tenant's context and reports whether it was running.
2. Stopping one tenant leaves every other tenant's context untouched.
3. Restarting a tenant ends the previous context and registers the new one.
4. A second `Stop` returns `false` and does not panic.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  r.Start(ctx, "acme"); r.Stop("acme")
Output: true, and the acme context reports context.Canceled
```

**Example 2:**

```
Input:  r.Stop("unknown")
Output: false
```

**Example 3:**

```
Input:  r.Start(ctx, "acme") twice
Output: the first context is finished, the second is live
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Registry teardown** | Removing the entry is bookkeeping; calling the cancel is the actual stop. |
| 2 | **Cancel funcs as owned resources** | Whoever stores one is responsible for calling it exactly where the lifetime ends. |
| 3 | **Isolated cancellation** | Each tenant's context is a separate child, so stopping one cannot touch the others. |

## Hint

`Start` handles the restart case correctly. Compare it, line by line, with `Stop`.

## Validate

```bash
make verify
go test -race ./...
```
