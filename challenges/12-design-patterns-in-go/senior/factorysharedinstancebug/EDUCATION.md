# One Session for Everyone

## Intuition

Resetting the fields makes the *new* caller's view correct. It does nothing for the
caller that is still holding the same pointer from a moment ago: their session is
silently re-owned, name and cart and all.

This is the factory pattern inverted into a singleton. The give-away is that
`NewSession` returns an address it did not create — nothing about a constructor
should be shared.

The allocation it saves is one small object per session. Escape analysis makes that
cheap, and correctness is not negotiable against it.

## Approach

1. Build and return a fresh `Session` per call.
2. Drop the package-level scratch value; nothing else uses it.

## Solution

```go
func NewSession(user string) *Session {
	return &Session{User: user}
}
```

## Walkthrough

`a := NewSession("ada"); a.Add("book"); b := NewSession("bob")`: the second call
overwrites `User` and clears `Items` on the object `a` also points at, so `a` loses
its book and gains Bob's name. `NewCart` compounds it — two carts built in sequence
end up as one object holding the last caller's items.

With `&Session{User: user}` each caller owns its own object, and `NewCart` works
unchanged because it builds on `NewSession`.

## Pitfalls

- Returning `*scratch` (a copy of the struct): the `Items` slice header is copied
  too, so two sessions still share one backing array.
- Guarding the scratch value with a mutex: it removes the data race and keeps the
  aliasing — callers still hold one object.
- Using `sync.Pool` for sessions: a pool hands out objects the caller must return,
  which is a different lifetime contract than "here is your session".
- Keeping the reset and calling it "defensive": the reset *is* the destructive step
  for whoever holds the previous pointer.
- Concluding it works from a test that builds one session at a time.
