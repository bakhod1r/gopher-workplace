# Lights Under Command

**Level:** junior  
**Topic:** 12-design-patterns-in-go — command

## Context

A home-automation panel used to call `light.On()`, `light.Off()` and
`light.Dim(40)` directly from every button handler. Adding a "run this at 7pm"
scheduler meant those calls had to be stored and replayed, so each request became
an object: a small value that knows its receiver, its arguments, and how to run
itself. The panel now only holds `Command` values and an `Invoker` that runs them.

## Task

Implement the stub(s) in [commandinvoke.go](commandinvoke.go):

1. `TurnOn.Execute` switches the light on and leaves `Level` alone.
2. `TurnOff.Execute` switches the light off and sets `Level` to 0.
3. `SetLevel.Execute` writes the level and syncs `On` — a level above 0 turns the
   light on, level 0 turns it off.
4. `Invoker.Run` executes every command in the order it was passed, skipping nil
   commands, and returns how many it ran.
5. `Invoker.Executed` reports the running total across every `Run` call.

The `Invoker` must not mention `Light` — it only knows the `Command` interface.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  l := Light{Level: 7}; TurnOn{&l}.Execute()
Output: Light{On: true, Level: 7}
```

**Example 2:**

```
Input:  inv.Run(SetLevel{&l, 40}, TurnOff{&l}, TurnOn{&l})
Output: 3, and l == Light{On: true, Level: 0}
```

**Example 3:**

```
Input:  inv.Run(nil, TurnOn{&l}, nil)
Output: 1      // nil commands are skipped and not counted
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Command pattern** | A request becomes an object holding its receiver and arguments, so it can be stored, passed and replayed. |
| 2 | **Interfaces** | `Invoker` depends on `Execute()`, not on `Light`; that is what decouples the button from the device. |
| 3 | **Pointer fields** | The command holds `*Light`, so a value-receiver `Execute` still mutates the real light. |
| 4 | **Variadic parameters** | `cmds ...Command` is an ordinary slice inside `Run`; iterating it in order defines execution order. |
| 5 | **Nil interface values** | A nil `Command` is a real element of the slice — calling `Execute` on it panics, so it must be tested for. |
| 6 | **Struct state** | `Invoker` accumulates a count across calls, which is why `Run` needs a pointer receiver. |

## Hint

`Run` never asks *what* a command is. It only asks whether it is nil, then calls
`Execute`.

## Validate

```bash
make verify
```
