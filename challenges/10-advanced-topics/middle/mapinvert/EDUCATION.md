# Flip A Map, Sized Up Front

## Intuition

You know exactly how many entries you might insert before inserting any of them. Handing that number to `make` turns a series of growth-and-rehash steps into one allocation.

## Approach

1. `make(map[int]string, len(m))`.
2. Range `m` and set `out[v] = k`.
3. Return `out`.

## Solution

```go
// Invert returns a map from each value in m to its key.
//
// When several keys share a value, any one of them may win. The result is
// allocated with room for the whole input so it never rehashes.
//
// Examples:
//
// 	Invert(map[string]int{"a": 1}) => map[int]string{1: "a"}
func Invert(m map[string]int) map[int]string {
	out := make(map[int]string, len(m))
	for k, v := range m {
		out[v] = k
	}
	return out
}
```

## Walkthrough

`len(nil)` is 0 and ranging nil yields nothing, so the nil input falls out of the same two lines and still returns a usable empty map.

## Pitfalls

- Returning nil for an empty input, which panics the caller on the first write.
- Using `make(map[int]string)` with no hint and paying for growth.
- Assuming iteration order picks a predictable winner among duplicate values — it does not.
