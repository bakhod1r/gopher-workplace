# Adapting to fmt.Stringer

**Level:** junior  
**Topic:** 12-design-patterns-in-go — adapter

## Context

`Money` comes from the billing package and renders itself with `Display()`. Every
logging and templating call in the codebase expects `fmt.Stringer`. Billing is not
going to rename its method, so the two are joined by adapters — one for the type,
one for a bare function, and one that wraps any `Stringer` in a label.

## Task

Implement the stub(s) in [adapterstringer.go](adapterstringer.go):

1. Implement `MoneyString.String` by delegating to the adaptee's `Display`.
2. Implement `StringerFunc.String`, the func-to-interface adapter.
3. Implement `Labelled.String`: `"label: <inner>"`, and `"label: <nil>"` when the
   wrapped `Stringer` is nil.

All three must work wherever `fmt.Stringer` is accepted, including `fmt.Sprintf("%v", …)`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  MoneyString{M: Money{Cents: 1234, Currency: "EUR"}}.String()
Output: "12.34 EUR"
```

**Example 2:**

```
Input:  StringerFunc(func() string { return "computed" }).String()
Output: "computed"
```

**Example 3:**

```
Input:  Labelled{Label: "total"}.String()
Output: "total: <nil>"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Adapter pattern** | The adapter adds no logic — it renames a capability so an existing interface is satisfied. |
| 2 | **Methods on func types** | A named func type can have methods; that is how `http.HandlerFunc` turns a function into an interface value. |
| 3 | **fmt.Stringer** | `fmt` calls `String()` automatically for `%v`, so satisfying the interface changes formatting everywhere. |
| 4 | **Nil interface values** | `l.S == nil` must be checked before calling through it; a nil interface has no method to call. |
| 5 | **Composition** | A `Labelled` wrapping a `Labelled` is still a `Stringer`, so adapters stack. |

## Hint

`StringerFunc.String` has a receiver that is itself the function.

## Validate

```bash
make verify
```
