# Deleting From A Map, And What Reads Back

**Level:** junior  
**Topic:** 10-advanced-topics

## Context

`delete` has no return value and never fails. Removing a key that was never there does nothing at all, and reading a key that has been removed hands back the value type's zero — indistinguishable, on its own, from a key whose stored value happened to be zero. The comma-ok form is what separates the two.

## Task

Implement `DeleteKeys` in [mapdelete.go](mapdelete.go):

1. Delete every key in `keys` from `m`.
2. Return `len(m)` afterwards, whether any of those keys still reads back with `ok == true`, and the sum of the values read back for them.

## Examples

**Example 1:**

```
Input:  m = {"a":1,"b":2}, keys = ["a"]
Output: 1, false, 0
```

**Example 2:**

```
Input:  m = {"a":1,"b":2}, keys = ["z"]
Output: 2, false, 0
```

**Example 3:**

```
Input:  m = {"a":1}, keys = ["a","a"]
Output: 0, false, 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`delete` is a no-op on a missing key** | No error, no panic, no change to `len`. |
| 2 | **The comma-ok read** | `v, ok := m[k]` is the only way to tell "absent" from "present and zero". |
| 3 | **Deleting is idempotent** | The second and third delete of the same key change nothing. |

## Hint

After the deletes, read each key back with the two-value form.

## Validate

```bash
make verify
```
