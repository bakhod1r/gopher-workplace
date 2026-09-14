# Registered Constructors

**Level:** middle  
**Topic:** 06-design-patterns-in-go — factory

## Context

Every notifier kind lived in one `switch` inside the core package, so adding a
webhook meant editing core and importing the webhook package there. Registering
constructors inverts that: each notifier package registers itself, and core only
knows how to look a kind up and call it.

## Task

Implement the stub(s) in [factoryregistryfn.go](factoryregistryfn.go):

1. Choose the `Registry` field(s) and implement `NewRegistry`.
2. Implement `Register`: reject an empty kind (`ErrEmptyKind`), a nil constructor
   (`ErrNilFactory`), and a duplicate (`ErrDuplicate`) — a rejected registration
   changes nothing.
3. Implement `Kinds` (sorted) and `Create`: unknown kind reports `ErrUnknownKind`,
   and a constructor's own error is returned unchanged with a nil `Notifier`.
4. Implement `CreateAll`: build every spec in **sorted kind order**, stopping at the
   first failure and returning what was built so far along with the error.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
r.Register("email", emailCtor)
r.Create("email", "ops@example.com")
Output: an email notifier, nil
```

**Example 2:**

```
Input:  r.Create("sms", "")      // never registered
Output: nil, ErrUnknownKind
```

**Example 3:**

```
r.CreateAll(map[string]string{"email": "a", "zzz": "b"})
Output: [the email notifier], ErrUnknownKind
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Factory pattern** | Registering constructors moves the "which type" decision out of the consumer entirely. |
| 2 | **Function values as data** | A `Constructor` in a map is a factory that can be added to at run time. |
| 3 | **Comma-ok lookup** | Distinguishes "registered" from "registered as nil" — which `Register` already prevents. |
| 4 | **Map iteration order** | Randomised in Go, so both `Kinds` and `CreateAll` must sort to be deterministic. |
| 5 | **Partial results** | `CreateAll` returns what it built alongside the error, because those products may need closing. |
| 6 | **Error transparency** | A constructor's error belongs to the constructor; wrapping it in a registry error hides it. |

## Hint

`CreateAll` iterating a map directly is not deterministic. Sort the keys first.

## Validate

```bash
make verify
```
