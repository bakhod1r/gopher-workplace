# The Default That Never Lands

**Level:** senior  
**Topic:** 06-design-patterns-in-go — strategy

## Context

Most call sites pass a retry strategy. One of them — the health checker — leaves it
out, expecting `DefaultRetry`. It has been crashing on its first retry with

```
panic: runtime error: invalid memory address or nil pointer dereference
```

The constructor plainly has a nil check, and `DefaultRetry` plainly exists.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[strategydefaultbug.go](strategydefaultbug.go). Find it and fix it.

A client built with a nil strategy must behave exactly like one built with
`DefaultRetry`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  NewClient(nil, 3).Waits()
Want:   [100 100 100]
Got:    panic: nil pointer dereference
```

**Example 2:**

```
Input:  NewClient(nil, 4).TotalWait()
Want:   400
Got:    panic
```

**Example 3:**

```
Input:  NewClient(Exponential(10), 4).Waits()
Output: [10 20 40 80]      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Strategy pattern** | "No strategy given" is a case the owner of the algorithm must resolve, once, at construction. |
| 2 | **Nil function values** | A nil `Retry` is a legal value that only fails when called — far from where it was accepted. |
| 3 | **Assignment vs evaluation** | Naming a value is not using it; the check can be right while nothing is stored. |
| 4 | **Blank identifier** | `_ =` silences the compiler's unused-value complaint, which is what let this ship. |
| 5 | **Fail-fast construction** | Substituting the default in the constructor keeps every later call site simple and crash-free. |

## Hint

The nil check runs. Ask what it changes.

## Validate

```bash
make verify
```
