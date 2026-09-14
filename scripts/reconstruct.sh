#!/usr/bin/env bash
# reconstruct.sh — RETIRED.
#
# This script built the old layout, challenges/<level>/<NN-topic>/<NN-subtopic>/,
# from an external roadmap checkout. That layout is gone: level is now the
# INNERMOST dir (challenges/<NN-topic>/[<MM-subtopic>/]<level>/<puzzle>/) and
# topic numbering is the learning-path order, 01-08. Running the old logic here
# would create a second, parallel challenges/junior/... tree.
#
# The grid it used to scaffold is fully authored (2252 puzzles, no .keep left),
# so there is nothing left to reconstruct. Use instead:
#
#   bash scripts/hierarchy-skeleton.sh        # regenerate challenges/HIERARCHY.md
#   scripts/coverage.sh <slot>                # covered set for a slot
#   scripts/scaffold.sh <slot> <name> <Func>  # create one new puzzle
#
# The old roadmap-driven version, including its J/M/S/T level map, is in git
# history if a future topic needs to be scaffolded from the roadmap again.
set -euo pipefail

cat >&2 <<'MSG'
reconstruct.sh is retired — it targets the old level-first layout.

  regenerate the listing:  bash scripts/hierarchy-skeleton.sh
  add one puzzle:          scripts/scaffold.sh <topic>/[<subtopic>/]<level> <name> <Func>

See challenges/PLAN.md for the current structure.
MSG
exit 1
