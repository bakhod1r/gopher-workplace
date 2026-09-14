# How Many Times Does It Appear

## Intuition

Counting is the simplest fold there is: start at zero and add one whenever the element matches.

## Approach

1. Declare `n := 0`.
2. Range `b` and increment `n` when the element equals `c`.
3. Return `n`.

## Solution

```go
// Count returns how many bytes of b equal c.
//
// One pass, one counter, no allocation.
//
// Examples:
//
// 	Count([]byte("banana"), 'a') => 3
func Count(b []byte, c byte) int {
	n := 0
	for _, v := range b {
		if v == c {
			n++
		}
	}
	return n
}
```

## Walkthrough

Ranging a nil slice runs zero iterations, so `n` stays 0 with no nil check.

## Pitfalls

- Using `for i, v := range b` and leaving `i` unused, which does not compile.
- Declaring the counter inside the loop, which resets it every iteration.
- Converting to a string first, which copies the bytes.
