# Deleting From A Map, And What Reads Back

## Intuition

`delete(m, k)` removes the entry if it exists and otherwise does nothing. Because a subsequent read yields the zero value, the sum asked for here is always 0 — and that is the point of the exercise: the zero is not evidence that the value was 0, only that the key is gone.

## Approach

1. Delete each key in turn.
2. Read each of those keys back with `v, ok := m[k]`, accumulating `ok` and `v`.
3. Return `len(m)`, the accumulated flag, and the sum.

## Solution

```go
func DeleteKeys(m map[string]int, keys []string) (size int, anyPresent bool, sum int) {
	for _, k := range keys {
		delete(m, k)
	}
	for _, k := range keys {
		if v, ok := m[k]; ok {
			anyPresent = true
			sum += v
		}
	}
	return len(m), anyPresent, sum
}
```

## Walkthrough

Deleting all keys first and reading afterwards matters when `keys` holds duplicates: interleaving the two would read a key back before a later duplicate deleted it, which is still correct here but stops being obvious.

`delete` on a nil map is also a no-op, so nothing in this function needs a nil guard — a nil map is safe to read from and to delete from, and only writing to one panics.

Note what `delete` does not do: it does not shrink the map. A map that held a million entries and now holds ten still owns the buckets for a million. Releasing that memory requires building a fresh map.

## Pitfalls

- Deleting while ranging over the same map — legal in Go, but whether the deleted key is still visited is unspecified.
- Testing presence with `if m[k] != 0`, which misreports every entry whose value is 0.
- Expecting `len` to drop for a key that was not there.
