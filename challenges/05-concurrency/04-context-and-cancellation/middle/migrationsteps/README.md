# Roll the Schema Back on a Context the Deploy Cannot Kill

**Level:** middle
**Topic:** 05-concurrency → 04-context-and-cancellation

## Context

A deploy applies a set of schema migrations in order. If step three fails, or the release engineer hits Ctrl-C halfway through, the database must end up exactly where it started — so the applied steps are undone in reverse. The trap is running that rollback on the deploy context: it is *already cancelled*, so every `Undo` returns instantly without doing anything and the schema is left in a state no version of the code understands. The rollback needs a context detached from the deploy, with a budget of its own.

## Task

Implement the exported function(s) in [migrationsteps.go](migrationsteps.go) so that:

1. Walk `steps` in order; before each one, abort if `ctx.Err()` is non-nil.
2. Run `step.Apply(ctx)` under the deploy context and record the step as applied only when it returns nil.
3. On any abort — cancellation or a failing `Apply` — undo the applied steps in reverse order, then return `(nil, err)`.
4. Run every `Undo` on `context.WithTimeout(context.WithoutCancel(ctx), rollbackBudget)`, created once for the whole rollback and released with `defer cancel()`.
5. Ignore the errors from `Undo`: the abort reason is what the caller needs.
6. On success return the applied names in order and a nil error.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  ApplySchema(live ctx, [add_column, backfill, drop_old], time.Hour)
Output: ["add_column", "backfill", "drop_old"], nil   (nothing undone)
```

**Example 2:**

```
Input:  ApplySchema(live ctx, [add_column, backfill(fails), drop_old], time.Hour)
Output: nil, errDDL   (undo order: ["add_column"])
```

**Example 3:**

```
Input:  ApplySchema(live ctx, steps where backfill aborts the deploy, time.Hour)
Output: nil, context.Canceled   (undo order: ["backfill", "add_column"])
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cleanup on cancellation** | Compensating work triggered *by* a cancellation cannot run on the cancelled context, or it no-ops. |
| 2 | **`WithoutCancel` + a fresh budget** | Detaching drops the parent deadline too; a rollback still needs a ceiling. |
| 3 | **Reverse-order compensation** | Undo is the mirror of apply: last applied, first undone. |

## Hint

Keep a slice of the steps that actually succeeded, and write the rollback once as a closure both error paths can call.

## Validate

```bash
make verify
```
