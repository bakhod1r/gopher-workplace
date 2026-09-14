# Plugin Registry

**Level:** junior  
**Topic:** 06-design-patterns-in-go — registry

## Context

Compression plugins used to be selected by a `switch` in the encoder. Every new
codec meant editing that switch, so the team inverted it: each codec registers
itself by name, and the encoder only ever asks the registry for a name.

## Task

Implement the stub(s) in [registryregister.go](registryregister.go):

1. Implement `Register`, which stores a plugin under a name, replacing any
   previous entry for that name. A nil plugin or an empty name is ignored.
2. Implement `Lookup`, which returns the plugin and whether the name was found.
3. Implement `Len`, which reports how many names are registered.

The zero `Registry` must be usable — `var r Registry` followed by `Register` has
to work, and two registries must never share storage.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  var r Registry; r.Register("gzip", &Plugin{"gzip", 1}); r.Lookup("gzip")
Output: &Plugin{Name: "gzip", Version: 1}, true
```

**Example 2:**

```
Input:  r.Lookup("brotli")
Output: nil, false
```

_Explanation:_ a miss reports `false` and hands back no plugin at all.

**Example 3:**

```
Input:  r.Register("gzip", &Plugin{"gzip", 1}); r.Register("gzip", &Plugin{"gzip", 2}); r.Len()
Output: 1
```

_Explanation:_ registering a name twice replaces the entry; it does not add one.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Registry pattern** | Names are the contract: producers register under one, consumers ask for one, and neither imports the other. |
| 2 | **Maps** | Assigning to an existing key replaces its value, so "register twice" is "last wins" for free. |
| 3 | **Nil maps** | A nil map reads fine but panics on write, so the zero `Registry` must create its map on the first `Register`. |
| 4 | **Comma-ok** | `v, ok := m[k]` is what separates "registered nothing" from "not registered". |
| 5 | **Pointer receivers** | `Register` must take `*Registry`, otherwise the created map is written into a copy and lost. |
| 6 | **Zero values** | Making the zero value useful saves every caller a constructor. |

## Hint

`Lookup` and `Len` work on a nil map already. Only one of the three methods has
to create it.

## Validate

```bash
make verify
```
