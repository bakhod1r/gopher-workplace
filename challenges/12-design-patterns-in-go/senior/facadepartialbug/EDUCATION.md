# Half-Provisioned Accounts

## Intuition

The facade sells an atomic operation over subsystems that share no transaction.
The only tool it has is compensation: for each step that succeeded, call the
thing that reverses it. Compensation is a stack discipline, not a set operation —
undoing is a *path* back through the states the run walked forward through.

The rollback here walks the applied prefix forward. Each `Undo` is individually
correct, and the composition is still wrong, because the operations do not
commute: reversing `+10` while the `*3` is still in effect subtracts ten from a
tripled number.

That is why the symptom looks like data corruption rather than a missing
rollback. The rollback ran; it just landed on a state the account was never in.

## Approach

1. Keep the prefix `p.steps[:i]` — the steps that actually applied.
2. Iterate it **backwards**.
3. Call each `Undo`, then return the wrapped error.

## Solution

```go
for _, done := range slices.Backward(p.steps[:i]) {
	done.Undo(acct)
}
```

with `"slices"` added to the imports. The index form is equivalent:

```go
for j := i - 1; j >= 0; j-- {
	p.steps[j].Undo(acct)
}
```

## Walkthrough

`grant(+10)`, `multiply(*3)`, `notify` (fails) on a fresh account: quota goes
0 → 10 → 30, then `notify` returns an error with `i == 2`, so the prefix is
`[grant multiply]`.

Backwards: `undo multiply` divides 30 by 3 → 10; `undo grant` subtracts 10 → 0.
The account is exactly as `Run` found it.

Forwards, as shipped: `undo grant` subtracts 10 from 30 → 20; `undo multiply`
divides 20 by 3 → 6. Six is not a state the run ever produced — it is the
integer-division residue of unwinding in the wrong order.

The failing step is outside the prefix by construction, so `undo notify` never
runs; and when the *first* step fails, `p.steps[:0]` is empty and rollback is a
zero-iteration loop.

## Pitfalls

- Undoing forwards, on the theory that "each undo reverses its own step" — true
  individually, false in composition.
- Rolling back `p.steps[:i+1]`, which undoes a step that never applied — usually
  double-releasing something.
- Reversing with `slices.Reverse(p.steps)` in place: it rolls back correctly once
  and permanently corrupts the provisioner's step order.
- Stopping the rollback at the first `Undo` that misbehaves, leaving the earlier
  steps applied — compensation must run to completion.
- Returning the raw subsystem error, dropping the name of the step that failed.
- Assuming a step's `Apply` left nothing behind when it returned an error; if a
  subsystem can fail *after* mutating, it needs its own internal compensation.
