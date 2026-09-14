# Composable Rules

## Intuition

A strategy type becomes far more useful once combinations of strategies are also
strategies. `All` and `Any` are the two obvious combinators, `Not` the third, and
together they let a caller express any validation shape without adding a function
to this package.

The identity cases fall out of the definitions: `All` of nothing has no complaint
to report, and `Any` of nothing has nobody who could have accepted — but returning
a complaint there would make `Any()` stricter than `Any(rule)`, so both neutral
cases accept.

## Approach

1. Base rules return their message or `""`.
2. `All` loops, returning the first non-empty message.
3. `Any` loops, returning `""` on the first acceptance, while remembering the first
   complaint to report if none accepts.
4. `Not` calls the inner rule (treating nil as "accepts") and flips the outcome.
5. Every combinator returns a closure, never nil.

## Solution

```go
func NonEmpty(s string) string {
	if s == "" {
		return "empty"
	}
	return ""
}

func MaxLen(n int) Rule {
	return func(s string) string {
		if len(s) > n {
			return "too long"
		}
		return ""
	}
}

func NoSpaces(s string) string {
	if strings.Contains(s, " ") {
		return "has spaces"
	}
	return ""
}

func All(rules ...Rule) Rule {
	return func(s string) string {
		for _, r := range rules {
			if r == nil {
				continue
			}
			if msg := r(s); msg != "" {
				return msg
			}
		}
		return ""
	}
}

func Any(rules ...Rule) Rule {
	return func(s string) string {
		first := ""
		for _, r := range rules {
			if r == nil {
				continue
			}
			msg := r(s)
			if msg == "" {
				return ""
			}
			if first == "" {
				first = msg
			}
		}
		return first
	}
}

func Not(r Rule, msg string) Rule {
	return func(s string) string {
		if r == nil || r(s) == "" {
			return msg
		}
		return ""
	}
}
```

## Walkthrough

`Any(NoSpaces, MaxLen(3))("a b")`: `NoSpaces` complains, so the loop records
`"has spaces"` as the first complaint and continues; `MaxLen(3)` accepts a
three-character string, so `Any` returns `""` immediately and the recorded complaint
is discarded. With `"a b c"` both complain, nobody accepts, and the recorded first
complaint is what comes back.

`All(NonEmpty, Any(NoSpaces, MaxLen(10)))` shows the closure property: the inner
`Any` is just another `Rule` to `All`, needing no special handling.

## Pitfalls

- `Any` returning the *last* complaint, because it overwrites its variable each
  iteration instead of keeping the first.
- `Any` returning `"none matched"` — the composition must speak in its members'
  messages.
- Returning `nil` from `All()`/`Any()`, which turns an empty rule set into a panic
  at the call site.
- Not skipping nil members: a single optional rule then takes down the composition.
- Running every member in `All` and joining the complaints, when the contract is the
  first one — and later rules may not even be safe to run after an earlier failure.
- `Not` calling `r(s)` before checking `r == nil`.
