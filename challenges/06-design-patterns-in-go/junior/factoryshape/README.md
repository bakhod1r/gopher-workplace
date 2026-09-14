# Shape Factory

**Level:** junior  
**Topic:** 12-design-patterns-in-go — factory

## Context

Shapes arrive from a config file as a kind plus two numbers. Every caller that had
to decide which struct to build ended up with its own copy of the same `switch`.
A factory holds that decision once and hands back a `Shape` — callers only speak
the interface.

## Task

Implement the stub(s) in [factoryshape.go](factoryshape.go):

1. Implement `Rect` and `Circle`'s `Area` and `Perimeter` (use the `Pi` constant).
2. Implement `New`: `"rect"` uses both dimensions, `"square"` uses `a` for both
   sides and returns a `Rect`, `"circle"` uses `a` as the radius and ignores `b`.
   Any other kind, or a negative dimension, yields `nil`. Zero is a valid dimension.
3. Implement `TotalArea`, summing every non-nil shape.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  New("rect", 2, 3).Area()
Output: 6
```

**Example 2:**

```
Input:  New("square", 4, 0)
Output: a Shape with Kind() == "rect", Area() == 16, Perimeter() == 16
```

**Example 3:**

```
Input:  New("hexagon", 1, 1)
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Factory pattern** | One place decides which concrete type to build; callers depend only on the interface. |
| 2 | **Interfaces as return types** | Returning `Shape` lets `New` produce different structs from one signature. |
| 3 | **Method sets** | `Rect` and `Circle` implement `Shape` with value receivers, so plain values satisfy it. |
| 4 | **Aliasing kinds** | `"square"` is not a new type — the factory maps it onto `Rect`, which is a decision it owns. |
| 5 | **Nil interface values** | Returning `nil` for an unknown kind means callers must check; `TotalArea` shows the shape of that check. |
| 6 | **Validation at construction** | Rejecting a negative dimension once beats every method defending against it. |

## Hint

`New` is a `switch` on the kind, and nothing else in the package needs one.

## Validate

```bash
make verify
```
