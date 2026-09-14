# Half-Provisioned Accounts

**Level:** senior  
**Topic:** 06-design-patterns-in-go — facade

## Context

Provisioning an account runs several subsystem calls behind one `Run`, and the
facade promises all-or-nothing: if any step fails, whatever already happened is
undone. Support keeps finding accounts that came out of a *failed* provisioning
run with a quota nobody granted them — smaller than the full grant, larger than
zero. The rollback runs. It just does not restore anything.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[facadepartialbug.go](facadepartialbug.go). Find it and fix it.

Required behaviour when a step fails:

- every step that already applied is undone, and the account is left exactly as
  `Run` found it;
- the compensating calls happen in the opposite order to the applies, because a
  later step builds on the state an earlier one produced;
- the failing step is **not** undone — it never applied.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
steps: grant(+10), multiply(*3), notify(fails)
start: Quota 0 -> 10 -> 30, then notify fails

Want: Quota 0        (undo multiply: 30/3 = 10, undo grant: 10-10 = 0)
Got:  Quota 6        (undo grant: 30-10 = 20, undo multiply: 20/3 = 6)
```

**Example 2:**

```
steps: grant(+10), multiply(*3), notify(fails)

Want log: [apply grant, apply multiply, apply notify, undo multiply, undo grant]
Got  log: [apply grant, apply multiply, apply notify, undo grant, undo multiply]
```

**Example 3:**

```
steps: notify(fails), grant(+10)      // the first step fails
Output: Quota untouched, nothing undone      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Facade pattern** | The facade promises one atomic operation over subsystems that have no shared transaction. |
| 2 | **Compensating actions** | Without a real transaction, "rollback" is a second call that reverses the first — and only if it runs in the right order. |
| 3 | **Non-commutative operations** | `+10` then `*3` is not `*3` then `+10`; undoing them out of order lands on a state that never existed. |
| 4 | **Reverse iteration** | `slices.Backward` (or a downward index loop) over the steps that succeeded. |
| 5 | **Slice bounds** | `p.steps[:i]` is exactly the applied prefix — the failing step at index `i` is excluded on purpose. |
| 6 | **Error wrapping** | The returned error names the step and keeps the cause, so `errors.Is` still works. |

## Hint

The set of steps to undo is right. The direction is not.

## Validate

```bash
make verify
```
