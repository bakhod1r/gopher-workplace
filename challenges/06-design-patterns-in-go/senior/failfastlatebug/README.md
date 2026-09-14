# Rejected, After the Fact

**Level:** senior  
**Topic:** 06-design-patterns-in-go — fail fast

## Context

Every rejected transfer returns the right error. Support still gets tickets:
customers see a debit for a transfer the app told them had failed, the audit log
has half-transfers in it that reconciliation cannot pair up, and one account
appears in the ledger that was never opened.

The validation is all there. It runs in the wrong place — after the ledger has
already been touched — and an error return cannot un-write an append-only log or
un-send an email.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[failfastlatebug.go](failfastlatebug.go). Find it and fix it.

Required behaviour of `Transfer`:

- a rejected transfer leaves **nothing** behind: balances untouched, no audit
  line, no notification, and no account brought into existence;
- the checks and their errors stay as they are — unknown account, same account,
  non-positive amount, insufficient funds;
- a successful transfer debits, credits, writes both audit lines and notifies,
  exactly as now;
- transferring the entire balance is allowed.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
l.Transfer("alice", "nobody", 30)
Output: ErrNoSuchAccount — alice still has 100, audit empty, no email
```

**Example 2:**

```
l.Transfer("nobody", "bob", 30); l.Balance("nobody")
Output: 0 — a rejected transfer does not open an account
```

**Example 3:**

```
l.Transfer("alice", "bob", 100)
Output: nil — the exact balance is affordable
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Fail fast** | Validate everything *before* the first irreversible act. The order of statements is the design, not a formatting detail. |
| 2 | **Side effects are not transactional** | A sent email and an append-only audit line cannot be rolled back by a `return err`. Anything past them is committed. |
| 3 | **All-or-nothing operations** | Callers reason about "it happened" or "it didn't". A partially applied operation is a state no caller has code for. |
| 4 | **Map writes create keys** | `m[k] -= n` on a missing key *inserts* it, so touching the ledger before checking membership makes the later check answer "yes". |
| 5 | **Check order matters to callers** | Which error comes back for an input that fails two checks is part of the contract; validate in the documented order. |
| 6 | **Compensating actions** | Undoing after the fact needs a second write that can itself fail. Not starting is strictly cheaper. |
| 7 | **Invariants as tests** | "Total money is conserved across a batch of rejected transfers" catches this class of bug better than checking each error value. |

## Hint

Read the function top to bottom and mark the first line that changes the world.
Count how many checks come after it.

## Validate

```bash
make verify
```
