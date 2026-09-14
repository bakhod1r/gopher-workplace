# Whichever init Ran First

**Level:** senior  
**Topic:** 06-design-patterns-in-go — registry

## Context

Codecs register themselves from `init` functions, each in its own file, and one
of them is named as the fallback for anything unregistered. It has worked since
the day it was written.

Then a file gets renamed in an unrelated cleanup, and the fallback stops
existing: every unknown codec name now returns `ErrNotFound` in production and
works fine on the machine of whoever renamed the file. Nothing about codecs
changed. What changed is which `init` ran first.

Go derives `init` order from the import graph and, within a package, from the
order the files are presented to the compiler — usually filename order. It is not
a contract, and a registry must not require one.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[registryinitorderbug.go](registryinitorderbug.go). Find it and fix it.

Required behaviour:

- `SetFallback` works whether the named codec has registered **already or not**;
  the two orders must be indistinguishable;
- a fallback that registers later takes effect from that moment;
- naming a codec that never registers means there is no fallback — `Get` reports
  false and `Encode` returns `ErrNotFound`;
- `SetFallback("")` clears it; `FallbackName` keeps reporting what was set;
- a registered name always beats the fallback.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
r.SetFallback("noop"); r.Register("noop", noop); r.Get("anything")
Output: the noop codec, true
```

**Example 2:**

```
r.Register("noop", noop); r.SetFallback("noop"); r.Get("anything")
Output: the same — order must not matter
```

**Example 3:**

```
r.SetFallback("never"); r.Encode("brotli", "hi")
Output: "", ErrNotFound
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Registry pattern** | Self-registration through `init` is the standard plug-in shape, and it comes with an unordered fill phase. |
| 2 | **`init` order is not a contract** | Cross-package order follows imports; within a package it follows the file list. Renaming a file can change it. |
| 3 | **Early vs late binding** | Resolving a name to a value at configuration time freezes whatever was there then; resolving at use time cannot be too early. |
| 4 | **Configuration is a name** | Store the identifier, not the object — the indirection is exactly what makes ordering irrelevant. |
| 5 | **Absent vs zero** | `r.codecs[name]` on a missing key yields a nil `Codec` and no complaint; the comma-ok form is the difference. |
| 6 | **Nil interface values** | A nil `Codec` stored in a field looks configured and panics on use — silence at the point of the mistake, a crash somewhere else. |
| 7 | **Order-independence as a test** | Build the same registry two ways and assert the results match; that is the property, and it is cheap to assert. |

## Hint

`SetFallback` stores two things. Only one of them can still be right if the codec
registers a millisecond later.

## Validate

```bash
make verify
```
