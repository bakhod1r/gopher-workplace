# Failing Options

**Level:** middle  
**Topic:** 12-design-patterns-in-go — functional options

## Context

The HTTP client's options grew rules: a timeout of zero means "no timeout" to the
transport, and a negative retry budget loops forever. Catching that at construction
is cheap; catching it in production is not. So `Option` gained a return value.

## Task

Implement the stub(s) in [optvalidate.go](optvalidate.go):

1. Implement `WithBaseURL`, `WithTimeout`, `WithRetries` — each validates its
   argument and returns the matching sentinel error (`ErrEmptyBaseURL`,
   `ErrBadTimeout`, `ErrBadRetries`) instead of writing an invalid value.
2. Implement `New`, which applies options in order and stops at the **first**
   failure, returning `(nil, err)` — no later option runs, and no partially
   configured client escapes.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  New()
Output: &Client{BaseURL: "http://localhost", Timeout: 5s, Retries: 3}, nil
```

**Example 2:**

```
Input:  New(WithBaseURL("https://api.example.com"), WithRetries(0))
Output: &Client{BaseURL: "https://api.example.com", Timeout: 5s, Retries: 0}, nil
```

**Example 3:**

```
Input:  New(WithRetries(-1), WithTimeout(0))
Output: nil, ErrBadRetries      // first failure wins; the timeout option never runs
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Functional options** | Same closure shape as the plain variant, with `error` added so an option can refuse. |
| 2 | **Sentinel errors** | `errors.New` package-level values let callers branch with `errors.Is` instead of matching strings. |
| 3 | **Error propagation** | Returning early on the first failure keeps the failure ordered and predictable. |
| 4 | **Zero values** | `Retries` of `0` is a legal setting; only `-1` is invalid, so "unset" and "zero" must not be conflated. |
| 5 | **Function types** | `Option` is a named func type, so any `func(*Client) error` converts to it. |

## Hint

The loop body is two lines: call the option, and return if it hands back an error.

## Validate

```bash
make verify
```
