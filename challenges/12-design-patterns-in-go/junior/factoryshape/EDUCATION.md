# Shape Factory

## Intuition

The factory's value is that the `switch` exists exactly once. Everything downstream
— `TotalArea`, renderers, exporters — works with `Shape` and never learns that a
square is a `Rect` with equal sides.

Validation belongs in the same place. Once `New` refuses negative dimensions, no
method has to ask whether its receiver makes sense.

## Approach

1. Implement the geometry with value receivers.
2. `New`: reject negatives first, then switch on the kind.
3. Map `"square"` onto `Rect{a, a}`.
4. Return `nil` from the default branch.
5. `TotalArea`: skip nils, sum the rest.

## Solution

```go
func (r Rect) Area() float64      { return r.W * r.H }
func (r Rect) Perimeter() float64 { return 2 * (r.W + r.H) }

func (c Circle) Area() float64      { return Pi * c.R * c.R }
func (c Circle) Perimeter() float64 { return 2 * Pi * c.R }

func New(kind string, a, b float64) Shape {
	if a < 0 || b < 0 {
		return nil
	}
	switch kind {
	case "rect":
		return Rect{W: a, H: b}
	case "square":
		return Rect{W: a, H: a}
	case "circle":
		return Circle{R: a}
	default:
		return nil
	}
}

func TotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		if s == nil {
			continue
		}
		total += s.Area()
	}
	return total
}
```

## Walkthrough

`New("square", 4, 0)` never looks at `b`. It returns `Rect{4, 4}`, whose `Kind()` is
`"rect"` — the test asserts that on purpose: the factory's job is to produce a
working shape, not to invent a type per configuration keyword.

`New("rect", 0, 5)` is allowed: a zero-area rectangle is degenerate but well defined,
while a negative side is not. Rejecting one and not the other is the kind of rule
that belongs in the factory rather than in each caller.

## Pitfalls

- Returning `Rect{}` or `Circle{}` for an unknown kind, so a typo silently produces
  a zero-area shape instead of a detectable `nil`.
- Rejecting zero along with negatives, which breaks the degenerate-rectangle case.
- Pointer receivers on the methods, so `Rect{2, 3}` no longer satisfies `Shape` and
  `New` has to return `&Rect{…}`.
- Adding a `Square` type that duplicates every `Rect` method.
- `TotalArea` skipping the nil check and panicking on the first unknown kind.
- `math.Pi` instead of the package's `Pi`, which makes the exact comparisons fail.
