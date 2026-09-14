# The Profile Shows One Function Doing Everyone's Work

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

After symbol interning was added to cut the profile's memory use, `serve` appears once in the report carrying the combined time of `net/http.(*conn).serve` and an unrelated internal pool's `serve`. The interner's symbol count is far lower than the number of distinct symbols in the binary — it is treating names as equal that merely end the same way.

## Task

Fix the single planted bug in [internerkeybug.go](internerkeybug.go):

1. Find and fix the one bug so distinct fully qualified names intern separately.
2. The same name interned twice must still return one shared copy and count once.
3. Names with no qualifier must keep working.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Intern("a.Foo"), Intern("b.Foo")
Output: "a.Foo", "b.Foo" (Len 2)
```

**Example 2:**

```
Input:  Intern("pkg.Handler") twice
Output: "pkg.Handler" (Len 1)
```

**Example 3:**

```
Input:  Intern("main")
Output: "main"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The key must be the identity** | Interning by anything narrower than the full name merges distinct entities. |
| 2 | **Normalisation is not free** | Stripping a qualifier discards exactly the part that disambiguates. |
| 3 | **Symbol names are structured** | Package paths, receivers and generic instantiations all matter in Go symbol names. |

## Hint

Two symbols with different packages produce the same map key.

## Validate

```bash
make verify
```
