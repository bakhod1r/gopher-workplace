# Shallow Clone

**Level:** staff  
**Topic:** 12-design-patterns-in-go — builder

## Context

One template builder is configured at start-up and cloned per request, so workers
can extend their own copy without locking:

```go
var template = NewBuilder().Name("base").Stage("fetch").Stage("verify").Env("MODE", "prod")

func handle(id string) Pipeline {
	return template.Clone().Name("w" + id).Stage("run-" + id).Env("WORKER", id).Build()
}
```

Workers see each other's environment variables, and `-race` reports concurrent map
writes on a map nobody thinks is shared.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[builderclonebug.go](builderclonebug.go). Find it and fix it.

The graded tests run **under the race detector** (`make test` passes `-race`) with
16 goroutines cloning one shared template. Every clone — including a clone of a
clone — must be fully independent, and the template must survive unchanged.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
base := NewBuilder().Stage("fetch").Env("MODE", "prod")
base.Clone().Env("MODE", "dev")

Want: base's MODE == "prod"
Got:  base's MODE == "dev"
```

**Example 2:**

```
a := base.Clone().Env("K", "a")
b := base.Clone().Env("K", "b")

Want: a has K=a, b has K=b
Got:  both have K=b
```

**Example 3:**

```
go test -race, 16 goroutines cloning one template

Want: ok
Got:  WARNING: DATA RACE — concurrent map writes
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Builder pattern** | A prototype/clone builder is only as isolated as its copy step. |
| 2 | **Shallow vs deep copy** | `*b` copies the struct: scalars are duplicated, slice headers and map references are not. |
| 3 | **Maps are references** | Every clone holds the same `map` value, so one write is visible to all of them — and races. |
| 4 | **Slice header copies** | The clone's `stages` shares a backing array; whether an append is visible depends on spare capacity, which makes the bug intermittent. |
| 5 | **Race-graded tests** | `-race` turns "usually fine" into a deterministic failure; the sibling-clone assertion catches it even without the detector. |
| 6 | **Transitive independence** | A clone of a clone must be independent too, which rules out copying only one level. |

## Hint

`clone := *b` duplicates three fields. Only one of them was a value.

## Validate

```bash
make verify
```
