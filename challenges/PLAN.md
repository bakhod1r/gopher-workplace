# Gopher Workplace — Challenge Plan

Practice repo mirroring the Go roadmap as broken-code-fix **puzzles**.

## Structure

```
challenges/<NN-topic>/[<MM-subtopic>/]<level>/<puzzle>/
                                                ├── go.mod
                                                ├── Makefile
                                                ├── <pkg>.go        # from-scratch stub, or one planted bug (§5e)
                                                ├── <pkg>_test.go   # red until fixed
                                                └── README.md       # story + task + topics to master
```

Three nesting levels, outermost first:

- **topic** `NN-name` — the learning-path key. Numbered `01`–`08`, contiguous,
  no gaps. Topic order *is* dependency order (see below).
- **subtopic** `MM-name` — **optional**. A topic either splits into subtopics
  (`01`, `02`, `05`) or drops straight to the level dirs (`03`, `04`, `06`,
  `07`, `08`). Subtopics renumber from `01` within their topic, in roadmap
  order.
- **level** ∈ `junior middle senior staff` — the **innermost** dimension,
  directly above the puzzle dir. Every topic and every subtopic carries all
  four.

Consequences of level being innermost:

- Level is a **difficulty ladder within one concept**, not a scope gate. The
  junior and staff puzzles under `05-concurrency/02-channels` teach channels;
  they differ in pressure (§5b) and depth (§5d), not in subject.
- Scope monotonicity is carried by the **topic/subtopic** axis alone: a puzzle
  may use concepts from any earlier topic, at any level.
- The grid is **rectangular**, not ragged — there is no topic that skips a
  level.

Empty slots hold a `.keep`; authoring a puzzle removes it. **0 remain.**

## Topic order (learning path)

The `NN` encodes the dependency chain — each topic only needs what precedes it.

| # | Topic | Why here |
|---|-------|----------|
| 01 | language-basics | values, types, composites, functions, pointers — everything else assumes them |
| 02 | methods-and-interfaces | behaviour on top of types; needed before any abstraction |
| 03 | error-handling | Go's error values are an interface — needs 02, needed by everything after |
| 04 | generics | type parameters over the types and interfaces of 01–03 |
| 05 | concurrency | goroutines, channels, sync, context — needs values, interfaces, errors |
| 06 | design-patterns-in-go | composes interfaces (02) + concurrency (05) into shapes |
| 07 | performance-engineering | measuring and tuning the code the earlier topics taught you to write |
| 08 | advanced-topics | `unsafe`, `reflect`, memory layout, escape analysis — deepest, last |

## Current state

2252 puzzles · 8 topics · 12 subtopics · 4 levels · 0 empty slots.

| Topic | Subtopic | junior | middle | senior | staff | total |
|-------|----------|--------|--------|--------|-------|-------|
| 01-language-basics | 01-variables-and-constants | 10 | 10 | 10 | 10 | 40 |
| 01-language-basics | 02-data-types | 20 | 20 | 18 | 12 | 70 |
| 01-language-basics | 03-composite-types | 28 | 28 | 26 | 18 | 100 |
| 01-language-basics | 04-functions | 30 | 30 | 30 | 30 | 120 |
| 01-language-basics | 05-pointers | 30 | 30 | 30 | 30 | 120 |
| 02-methods-and-interfaces | 01-methods | 30 | 30 | 30 | 30 | 120 |
| 02-methods-and-interfaces | 02-interfaces | 30 | 30 | 30 | 30 | 120 |
| 03-error-handling | — | 30 | 30 | 30 | 30 | 120 |
| 04-generics | — | 50 | 50 | 50 | 50 | 200 |
| 05-concurrency | 01-goroutines | 30 | 30 | 30 | 30 | 120 |
| 05-concurrency | 02-channels | 30 | 30 | 30 | 30 | 120 |
| 05-concurrency | 03-sync-and-atomics | 30 | 32 | 30 | 30 | 122 |
| 05-concurrency | 04-context-and-cancellation | 30 | 30 | 30 | 30 | 120 |
| 05-concurrency | 05-patterns-and-pitfalls | 30 | 30 | 30 | 30 | 120 |
| 06-design-patterns-in-go | — | 50 | 50 | 50 | 50 | 200 |
| 07-performance-engineering | — | 50 | 50 | 50 | 50 | 200 |
| 08-advanced-topics | — | 60 | 60 | 60 | 60 | 240 |
| **total** | | **568** | **570** | **564** | **550** | **2252** |

Puzzles ship **red** on purpose — a failing `make verify` in a fresh checkout is
the intended state, not a broken repo.

Roadmap topics not yet represented (standard-library, code-organization,
go-toolchain, testing-and-benchmarking, modern-language-features,
web-development, observability, runtime-and-internals, go-source-reading,
webassembly) have no directory. Adding one means inserting it at its
learning-path position and renumbering the topics after it — see
[ROADMAP.md](ROADMAP.md) for the full roadmap source list.

## Authoring a puzzle

1. Pick a slot. Copy `_template/`.
2. `go mod init github.com/gopher-workplace/challenges/<topic>/[<subtopic>/]<level>/<name>`
3. Intended behaviour in the doc comment; stage the red state per mode
   (GENERATION.md §5e): from-scratch stub (`panic("not implemented")`) for
   junior/concept puzzles, or one planted bug between
   `// CHANGE CODE BELOW/ABOVE THIS LINE` for senior/staff/debugging puzzles.
4. Drive it from `<pkg>_test.go` (red until fixed).
5. Reuse the standard `Makefile` (`verify` = fmt-check + vet + test).
6. Delete the slot's `.keep` if one is present.

## Run

```bash
make -C challenges/05-concurrency/02-channels/junior/<name> verify
make -C challenges/04-generics/staff/<name> verify
make verify        # every authored puzzle (root Makefile)
```
