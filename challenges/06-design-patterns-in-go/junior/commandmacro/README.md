# One Button, Many Commands

**Level:** junior  
**Topic:** 06-design-patterns-in-go — command

## Context

The automation panel gained a "Leaving home" button: lock the door, drop the
thermostat, kill the lights, arm the alarm. Rather than teach the button about four
devices, the team made a *macro* — a command that holds other commands. Because the
macro is itself a `Command`, the button code did not change at all, and macros can
contain macros ("Leaving home" reuses the whole "Night mode" macro).

## Task

Implement the stub(s) in [commandmacro.go](commandmacro.go):

1. `NewMacro` stores its arguments in order, dropping nil entries, and never
   returns nil — `NewMacro()` is a usable do-nothing command.
2. `Len` reports how many commands are stored directly; a nested macro counts as
   one.
3. `Add` appends more commands (dropping nils) and returns the macro so calls
   chain.
4. `Execute` runs every stored command in order, and stays replayable: running the
   macro twice runs each command twice.

`*Macro` must satisfy `Command`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  NewMacro(a, b, c).Execute()
Output: a runs, then b, then c
```

**Example 2:**

```
Input:  NewMacro(a, nil, b).Len()
Output: 2      // nil entries are dropped
```

**Example 3:**

```
Input:  inner := NewMacro(b, c); NewMacro(a, inner, d).Execute()
Output: a, b, c, d      // and outer.Len() == 3
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Command pattern** | A request is a value, so a collection of requests is just a slice of values. |
| 2 | **Composite shape** | The macro implements the same interface as its parts, which is what lets macros nest without special cases. |
| 3 | **Function adapters** | `CommandFunc` turns any `func()` into a `Command`, the same trick as `http.HandlerFunc`. |
| 4 | **Slices and append** | Storing and appending commands, and why `Add` returns the receiver to allow chaining. |
| 5 | **Nil interface values** | A nil entry in a `[]Command` panics on `Execute`, so it is filtered at the boundary instead. |
| 6 | **Method sets** | Methods on `*Macro` mean `*Macro` satisfies `Command`, not `Macro`. |

## Hint

`Execute` on a macro looks exactly like `Execute` on a leaf command from the
caller's side — that is the whole trick. It does not need to know whether a stored
command is a leaf or another macro.

## Validate

```bash
make verify
```
