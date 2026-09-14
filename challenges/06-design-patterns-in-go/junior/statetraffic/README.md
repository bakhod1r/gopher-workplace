# Traffic Light Cycle

**Level:** junior  
**Topic:** 06-design-patterns-in-go — state

## Context

A junction simulator drives its signals from a one-second clock. Every signal is
the same machine: three states in a fixed cycle, each held for its own number of
ticks, and the only input is time passing. No event ever chooses the next state —
the state itself decides how long it lasts and who follows it.

## Task

Implement the stubs in [statetraffic.go](statetraffic.go):

1. `Light.String` — `"green"`, `"yellow"`, `"red"`, and `"unknown"` for anything else.
2. `NewSignal` — start on `Green` with zero ticks elapsed; clamp any duration
   below 1 up to 1.
3. `Light`, `Elapsed`, `Changes` — the current light, the ticks it has been
   showing, and how many hand-overs have happened.
4. `Tick` — advance one tick; when the current light has served its full
   duration, move to the next light in the cycle green → yellow → red → green,
   reset `Elapsed` to 0 and increment `Changes`.
5. `TickN` — n ticks; a non-positive n does nothing.

`TickN(n)` must be indistinguishable from calling `Tick` n times.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  s := NewSignal(2, 1, 3); s.Tick()
Output: Light() == Green, Elapsed() == 1, Changes() == 0
```

**Example 2:**

```
Input:  s := NewSignal(2, 1, 3); s.TickN(2)
Output: Light() == Yellow, Elapsed() == 0, Changes() == 1
```

_Explanation:_ green served both of its ticks, so the second tick hands over.

**Example 3:**

```
Input:  s := NewSignal(2, 1, 3); s.TickN(6)
Output: Light() == Green, Elapsed() == 0, Changes() == 3
```

_Explanation:_ 2+1+3 ticks is one full cycle, and the cycle is closed — red leads back to green.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **State pattern, cyclic** | The transition is implicit in the state and the clock; there is no event to look up. |
| 2 | **iota constants** | `Green, Yellow, Red` are consecutive ints, which is what makes `(l + 1) % 3` the cycle. |
| 3 | **Modular arithmetic** | Wrapping with `%` closes the cycle without a three-way conditional. |
| 4 | **The `String()` method** | Implementing `fmt.Stringer` makes `%v` print `green` instead of `0`, including in test failures. |
| 5 | **Arrays vs slices** | `[3]int` indexed by the light is a fixed, value-copied lookup table — no allocation, no nil case. |
| 6 | **Invariants at construction** | Clamping in `NewSignal` means `Tick` never has to defend against a zero duration and loop forever. |

## Hint

The light and its duration share an index: `s.duration[s.light]`. What follows a
light is arithmetic, not a table.

## Validate

```bash
make verify
```
