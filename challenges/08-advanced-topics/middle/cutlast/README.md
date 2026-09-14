# Split At The Final Separator

**Level:** middle
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A path helper splits a directory from a file name. `strings.Split` builds a slice of every component just to look at the last one — an allocation per call for a job that is one index.

## Task

Implement [cutlast.go](cutlast.go):

1. Split `s` around the last `sep`, excluding the separator from both results.
2. When `sep` is absent, return `s`, the empty string, and false.
3. Return substrings of `s` and do not allocate.

Replace the stub body in [cutlast.go](cutlast.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  CutLast("a/b/c", '/')
Output: "a/b", "c", true
```

**Example 2:**

```
Input:  CutLast("abc", '/')
Output: "abc", "", false
```

**Example 3:**

```
Input:  CutLast("abc/", '/')
Output: "abc", "", true
```

_Explanation:_ A trailing separator gives an empty tail, but it was found.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **strings.LastIndexByte** | One backward scan, no allocation, -1 when absent. |
| 2 | **Substrings share storage** | `s[:i]` and `s[i+1:]` are new headers over the same bytes. |
| 3 | **found versus empty** | An empty `after` is not the same as no separator; the third result tells them apart. |

## Hint

One index lookup, then two slice expressions around it.

## Validate

```bash
make verify
```
