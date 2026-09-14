# Unset Is Not Zero

**Level:** middle  
**Topic:** 06-design-patterns-in-go — builder

## Context

The old builder defaulted any field that was still zero at `Build` time. It worked
until someone asked for `MaxConns(0)` (unbounded) and `Verbose(false)`, and got 256
connections and a chatty log. Go cannot tell a deliberate zero from an untouched
field on its own — the builder has to remember.

## Task

Implement the stub(s) in [builderdefaults.go](builderdefaults.go):

1. Design the `Builder` fields so "set" is distinguishable from "unset".
2. Implement `NewBuilder` and the chainable setters `Addr`, `Timeout`, `MaxConns`,
   `Verbose`.
3. Implement `IsSet(field)` for `"addr"`, `"timeout"`, `"maxconns"`, `"verbose"`;
   any other name is `false`.
4. Implement `Build`: unset fields take their `Default…` constant, set fields keep
   exactly what the caller passed — including zero values.

The zero `Builder` must work without `NewBuilder`, and `Build` must be repeatable.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  NewBuilder().Build()
Output: Server{Addr: "localhost:8080", Timeout: 30s, MaxConns: 256, Verbose: true}
```

**Example 2:**

```
Input:  NewBuilder().MaxConns(10).Build()
Output: Server{Addr: "localhost:8080", Timeout: 30s, MaxConns: 10, Verbose: true}
```

**Example 3:**

```
Input:  NewBuilder().MaxConns(0).Timeout(0).Verbose(false).Addr("").Build()
Output: Server{Addr: "", Timeout: 0, MaxConns: 0, Verbose: false}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Builder pattern** | The builder's state is richer than the product's: it records *whether* a field was chosen, not just what it holds. |
| 2 | **Zero value vs unset** | `0`, `""` and `false` are legal settings, so a zero-check default pass is wrong by construction. |
| 3 | **Presence tracking** | A parallel `set` flag (or a pointer field) is the standard way to carry presence alongside a value. |
| 4 | **Useful zero values** | `var b Builder` must build the full defaults, which rules out storing the defaults in the struct at construction. |
| 5 | **Method chaining** | Setters return `*Builder`; the presence flag is written in the same call. |

## Hint

Two pieces of information per field. The product only carries one of them.

## Validate

```bash
make verify
```
