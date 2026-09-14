# One Session for Everyone

**Level:** senior  
**Topic:** 12-design-patterns-in-go — factory

## Context

Support keeps reporting carts that empty themselves, and one customer briefly saw
another customer's name on the checkout page. The session factory reuses a
package-level struct "to avoid an allocation per request", resetting its fields
before handing it out.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[factorysharedinstancebug.go](factorysharedinstancebug.go). Find it and fix it.

Every call must produce a session that is independent of every other, whatever order
the calls and the mutations come in.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
a := NewSession("ada"); a.Add("book")
b := NewSession("bob")

Want: b.Len() == 0, a.Len() == 1, a.User == "ada"
Got:  b.Len() == 0, a.Len() == 0, a.User == "bob"
```

**Example 2:**

```
a := NewCart("ada", "book")
b := NewCart("bob", "pen")

Want: a.Items == ["book"], b.Items == ["pen"]
Got:  both are ["pen"]
```

**Example 3:**

```
Input:  NewSession("ada")
Output: a session for "ada" with no items      // one call in isolation: fine
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Factory pattern** | A factory's contract is a *new* product; reusing one instance turns it into a singleton by accident. |
| 2 | **Pointer identity** | Returning the same pointer means every caller holds one object, however carefully it is reset. |
| 3 | **Package-level mutable state** | Shared across callers, requests and goroutines — the reset only hides it until the second caller arrives. |
| 4 | **Escape analysis** | `&Session{}` in a constructor is one small allocation; avoiding it buys almost nothing. |
| 5 | **Aliasing symptoms** | "The value changed under me" and "I saw someone else's data" are the same bug seen from two sides. |
| 6 | **Test design** | A single-session test passes; only two live sessions expose it. |

## Hint

Reset or not, both callers are holding the same address.

## Validate

```bash
make verify
```
