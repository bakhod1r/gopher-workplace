# Sorting Strategies

## Intuition

Sorting is two decisions welded together: how to move elements, and how to compare
them. Only the second one varies per screen. Naming it (`Less`) and passing it in
turns three sort loops into one.

The `nil` default matters because a strategy is data: callers can leave it out, and
the function that owns the algorithm is the right place to say what "left out" means.

## Approach

1. Each strategy is a two-line comparison.
2. `Sort` clones the input.
3. Substitute `ByName` when `less` is nil.
4. Sort the clone stably, bridging `bool` to the `int` comparison `slices` wants.

## Solution

```go
func ByName(a, b Person) bool    { return a.Name < b.Name }
func ByAge(a, b Person) bool     { return a.Age < b.Age }
func ByAgeDesc(a, b Person) bool { return a.Age > b.Age }

func Sort(people []Person, less Less) []Person {
	if less == nil {
		less = ByName
	}
	out := slices.Clone(people)
	slices.SortStableFunc(out, func(a, b Person) int {
		switch {
		case less(a, b):
			return -1
		case less(b, a):
			return 1
		default:
			return 0
		}
	})
	return out
}
```

## Walkthrough

`Sort(input, ByAge)` clones the four people, then compares pairwise. `Al` and `Di`
are both 25, so `less(a,b)` and `less(b,a)` are both false, the comparison returns
`0`, and the stable sort leaves them in input order — `Al` before `Di`.

`ByAgeDesc` is the same machinery with `>`; nothing about `Sort` changes, which is
the point of the pattern.

## Pitfalls

- `slices.SortFunc` instead of `SortStableFunc` — equal ages then come out in an
  unspecified order.
- Returning `-1` when `less(a,b)` and `1` otherwise: that reports "greater" for
  equal elements and destroys stability.
- Sorting `people` in place and returning it, which mutates the caller's slice.
- `out := people` as the "copy" — that is the same backing array.
- Calling `less` before the nil check, which panics on `Sort(x, nil)`.
- Writing three exported `SortByName`/`SortByAge`/`SortByAgeDesc` functions, which
  is the duplication the pattern removes.
