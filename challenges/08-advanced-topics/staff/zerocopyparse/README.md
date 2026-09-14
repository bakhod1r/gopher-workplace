# Parsed Fields Change When The Next Record Is Read

**Level:** staff  
**Topic:** 08-advanced-topics

## Context

A log parser reads each line into one reused buffer and returns its fields without copying — the reason it is fast. Fields collected across records all come out holding the last record's text, because every one of them is a window onto the same buffer. Profiling kept the zero-copy design; the contract said the fields were the caller's to keep.

## Task

Fix the single planted bug in [zerocopyparse.go](zerocopyparse.go):

1. Find and fix the one bug so a returned field is unaffected by later writes to `line`.
2. A parse must cost at most one allocation — one owned copy shared by both parts, not one per field.
3. Splitting at the first `=`, rejecting lines without one, and keeping the key from overrunning into the value must not change.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Parse([]byte("host=db1"))
Output: {host db1}, true
```

**Example 2:**

```
Input:  buf := []byte("host=db1"); f := Parse(buf); copy(buf, "port=543")
Output: f is still {host db1}
```

**Example 3:**

```
Input:  Parse([]byte("noequals"))
Output: false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A view does not own** | Subslices of a reused buffer are valid only until the next read. |
| 2 | **One copy, many views** | Copy the record once and slice it; the parts share the owned copy at no extra cost. |
| 3 | **Capping the key** | `own[:i:i]` stops an append to the key from writing into the value next to it. |

## Hint

`own` is supposed to be owned.

## Validate

```bash
make verify
```
