# Error-Accumulating Builder

**Level:** middle  
**Topic:** 12-design-patterns-in-go — builder

## Context

Fluent chains and Go error handling fight each other: a setter that returns
`(*Mail, error)` cannot be chained. The standard resolution is to let the builder
carry its first error and go inert — callers write the whole chain, then check once
at `Build`.

## Task

Implement the stub(s) in [buildererr.go](buildererr.go):

1. Implement `NewMail`, `To`, `Subject`, `Body` — each returns the builder.
2. Record the **first** error only: `To` rejects addresses `validAddress` refuses (`ErrBadAddress`), `Subject` rejects `""` (`ErrEmptySubject`). Once an
   error is recorded, every later setter must record nothing at all.
3. Implement `Build`: return the recorded error if there is one, otherwise
   `ErrNoRecipient` when the `To` list is empty, otherwise the message. On any
   error the returned `Message` is the zero value.

`Build` must be repeatable — calling it twice returns the same result.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  NewMail().To("a@b.co").Subject("hi").Body("hello").Build()
Output: Message{To: ["a@b.co"], Subject: "hi", Body: "hello"}, nil
```

**Example 2:**

```
Input:  NewMail().Subject("").To("also-bad").Build()
Output: Message{}, ErrEmptySubject      // first failure wins
```

**Example 3:**

```
Input:  NewMail().Subject("hi").Build()
Output: Message{}, ErrNoRecipient
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Builder pattern** | Validation can live in the setters while the *reporting* stays in `Build`. |
| 2 | **Error accumulation** | Storing `err` in the builder is what lets a chain stay chainable. |
| 3 | **Short-circuiting** | `if m.err != nil { return m }` at the top of every setter is the whole no-op rule. |
| 4 | **Sentinel errors** | Callers branch with `errors.Is`, so the sentinel must survive to `Build` untouched. |
| 5 | **Standard library** | `validAddress` wraps `net/mail.ParseAddress`; address validity is decided there, not hand-rolled. |
| 6 | **Zero values** | An empty body is valid input; an empty recipient list is not. Only one of them is an error. |

## Hint

Every setter starts the same way, and it is not with the field it sets.

## Validate

```bash
make verify
```
