# The Nil That Isn't

**Level:** senior  
**Topic:** 06-design-patterns-in-go — factory

## Context

Callers do exactly what the docs say:

```go
r, err := New(kind)
if r == nil {
	// nothing to report through
}
```

For an unrecognised kind the error comes back correctly — and `r == nil` is
**false**, so the next call panics with a nil pointer dereference. Printing `r`
shows `<nil>`.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[factorynilifacebug.go](factorynilifacebug.go). Find it and fix it.

For every unsupported kind, the returned `Reporter` must compare equal to `nil`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
r, _ := New("syslog")
r == nil

Want: true
Got:  false      // and r prints as <nil>
```

**Example 2:**

```
r, err := New("syslog")
if err != nil && r == nil { return }
r.Report("boom")

Want: the guard returns
Got:  panic: invalid memory address or nil pointer dereference
```

**Example 3:**

```
Input:  New("log")
Output: a working reporter, nil      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Factory pattern** | The failure value is part of the contract: "no product" must be representable in the returned type. |
| 2 | **Interface representation** | An interface holds a (type, value) pair; it is nil only when **both** halves are. |
| 3 | **Typed nil** | A nil `*LogReporter` stored in a `Reporter` is a non-nil interface wrapping a nil pointer. |
| 4 | **Method calls on nil receivers** | They are legal — the panic comes later, when the method dereferences the receiver. |
| 5 | **fmt vs comparison** | `%v` prints `<nil>` for a typed nil, which is why this bug survives a debugging session. |
| 6 | **Returning errors** | Return the untyped `nil` on the failure path, never a typed nil variable. |

## Hint

Look at what type the failure path's value has, not at what it prints as.

## Validate

```bash
make verify
```
