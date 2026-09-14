# Gopher Workplace — project guide

Practice repo mirroring the Go roadmap as **broken-code-fix puzzles**. Each
puzzle is its own Go module the learner drives red→green — either by
implementing a stub from scratch (junior/concept) or fixing one planted bug
(senior/staff); see GENERATION.md §5e.

Full spec lives in [challenges/PLAN.md](challenges/PLAN.md) (structure) and
[challenges/GENERATION.md](challenges/GENERATION.md) (authoring law). Read both
before authoring. This file is the short orientation.

## Layout

```
challenges/<NN-topic>/[<MM-subtopic>/]<level>/<puzzle>/
    go.mod  Makefile  <pkg>.go  <pkg>_test.go  README.md
```

- **Topic is outermost**, numbered `01`–`08`, contiguous, in learning-path order.
- **Level is innermost**, directly above the puzzle: `junior middle senior staff`.
  Every topic carries all four.
- The subtopic level is **optional** — a topic either splits into `MM-subtopic`
  dirs or holds the four level dirs directly. Both shapes are current:

  | topic | shape | subtopics | puzzles |
  |-------|-------|-----------|---------|
  | 01-language-basics | subtopic | 5 | 450 |
  | 02-methods-and-interfaces | subtopic | 2 | 240 |
  | 03-error-handling | flat | — | 120 |
  | 04-generics | flat | — | 200 |
  | 05-concurrency | subtopic | 5 | 602 |
  | 06-design-patterns-in-go | flat | — | 200 |
  | 07-performance-engineering | flat | — | 200 |
  | 08-advanced-topics | flat | — | 240 |
  | **total** | | **12** | **2252** |

- Empty slots hold a `.keep`; authoring a puzzle deletes it. Currently **0**
  `.keep` remain — every slot in the eight topics above is authored.
- `_template/` = the shape to copy.
- Puzzles ship **red**: a `make verify` that fails is the expected state, not a
  broken repo.

## The one law (scope, GENERATION.md §2)

Learning path is a total order: `topic → subtopic → level`. A puzzle at position
`P` may only rely on Go concepts introduced **at or before `P`**. The target
subtopic is the concept taught (must be exercised); everything before is fair
game; everything after is forbidden.

Topic order **is** the dependency order — that is what the `NN` encodes:
basics → methods/interfaces → errors → generics → concurrency → patterns
(needs interfaces + concurrency) → performance (needs something to measure) →
advanced/internals (deepest, last). A `05-concurrency` puzzle may use anything
from topics 01–04; it may not use `reflect`/`unsafe` from topic 08.

Within one slot, level is the difficulty ladder, not a scope gate: junior and
staff puzzles in the same subtopic teach the same concept at different pressure.

Three independent axes rise with level:
- **scope** §2 — which concepts allowed.
- **difficulty dial** §5b — resource/scale pressure (junior=correctness only →
  staff=CPU/time ceiling + race-free concurrency). Encode as graded tests, not prose.
- **depth** §5d — how far under the language the bug lives (surface → memory model).

Also §5c **cumulative rule**: weave in ≥1–2 earlier covered concepts, listed in
README **Topics to Master**.

## Authoring a puzzle

1. Pick a `.keep` slot. Get its allowed history:
   `scripts/coverage.sh <NN-topic>/[<MM-subtopic>/]<level>`
2. Scaffold: `scripts/scaffold.sh <slot> <name> <Func>` — copies `_template/`,
   injects the covered set as a `COVERED:` block.
3. Module path: `github.com/gopher-workplace/challenges/<topic>/[<subtopic>/]<level>/<name>`
4. Stage the red state by the puzzle's mode (GENERATION.md §5e): **implement-
   from-scratch** stub (`panic("not implemented")`, no `CHANGE CODE` markers) for
   junior/concept puzzles, or **one planted bug** between `// CHANGE CODE
   BELOW/ABOVE THIS LINE` for senior/staff/debugging puzzles. Don't change the
   function signature or the task's tests.
5. Verify red→green. Delete the `.keep`.

Conventions: one mode per puzzle; each puzzle own `go.mod` (`go 1.26`); README has
Context / Task / Examples(≥3) / Topics to Master / hint; no `SOLUTION.md`; no
roadmap-path references in READMEs.

## Run

```bash
make -C challenges/<topic>/[<subtopic>/]<level>/<name> verify   # one puzzle
make verify        # every authored puzzle (verify = fmt-check + vet + test)
make list          # list all challenge modules
make hierarchy     # regenerate challenges/HIERARCHY.md from the tree
```

## Rules of engagement

- Never run `git commit`, `git push`, or `rm` (global limit).
- `bypassPermissions` default is on — act without asking.
