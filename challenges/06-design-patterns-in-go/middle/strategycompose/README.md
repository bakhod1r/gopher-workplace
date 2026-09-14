# Composable Rules

**Level:** middle  
**Topic:** 12-design-patterns-in-go — strategy

## Context

Validation started as one strategy per field and grew into "this field needs three
of them, that one needs either of two". Writing a new function for each combination
does not scale. Combinators do: if a composition of rules is itself a rule, the set
closes over `All`, `Any` and `Not`.

## Task

Implement the stub(s) in [strategycompose.go](strategycompose.go):

1. Implement the base rules `NonEmpty`, `MaxLen`, `NoSpaces` — a rule returns the
   complaint, or `""` when it accepts.
2. Implement `All`: report the **first** complaint in order, and run no further
   members after it.
3. Implement `Any`: accept if any member accepts; report the first complaint only
   when they all complain.
4. Implement `Not(r, msg)`: complain with `msg` when `r` accepts, accept otherwise.

Nil members are skipped, composing nothing accepts everything, and no combinator
ever returns a nil `Rule`. Compositions must nest.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  All(NonEmpty, MaxLen(3))("abcd")
Output: "too long"
```

**Example 2:**

```
Input:  Any(NoSpaces, MaxLen(3))("a b")
Output: ""            // MaxLen accepts it, so the composition does
```

**Example 3:**

```
Input:  Not(NoSpaces, "needs a space")("ab")
Output: "needs a space"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Strategy pattern** | When a combination of strategies is itself a strategy, the type closes under composition. |
| 2 | **Higher-order functions** | `All` takes rules and returns a rule — the composition is built once, then called many times. |
| 3 | **Short-circuiting** | `All` stops at the first complaint, `Any` at the first acceptance; both are observable behaviour, not an optimisation. |
| 4 | **Identity elements** | `All()` accepts everything and `Any()` does too — the neutral case has to be chosen deliberately. |
| 5 | **Nil function values** | Skipping nil members keeps a caller's optional rule from panicking the whole composition. |
| 6 | **Closures over slices** | The returned closure captures the member slice; it must not be disturbed by the caller afterwards. |

## Hint

`Any` needs to remember something before it can report anything.

## Validate

```bash
make verify
```
