#!/usr/bin/env bash
# coverage.sh — list the "covered set" for a puzzle slot.
#
# The learning path is one total order:  topic(NN) -> subtopic(MM).
# Level (junior/middle/senior/staff) is NOT part of the order — it lives inside
# a slot and sets pressure/depth, not scope. So all four levels of a slot share
# the same covered set. See challenges/GENERATION.md §1 and §3.
#
# Usage:
#   scripts/coverage.sh <NN-topic>[/<MM-subtopic>][/<level>]
#   scripts/coverage.sh 05-concurrency/02-channels
#   scripts/coverage.sh 05-concurrency/02-channels/staff   # level ignored for scope
#   scripts/coverage.sh 04-generics                        # flat topic
#   scripts/coverage.sh --count <slot>                     # just the number
#
# Run from anywhere; paths resolve to challenges/.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CH="$ROOT/challenges"

COUNT_ONLY=0
if [[ "${1:-}" == "--count" ]]; then COUNT_ONLY=1; shift; fi

TARGET="${1:-}"
if [[ -z "$TARGET" ]]; then
  echo "usage: scripts/coverage.sh [--count] <NN-topic>[/<MM-subtopic>][/<level>]" >&2
  exit 2
fi
TARGET="${TARGET#challenges/}"
TARGET="${TARGET%/}"

python3 - "$CH" "$TARGET" "$COUNT_ONLY" <<'PY'
import os, sys

ch, target, count_only = sys.argv[1], sys.argv[2], sys.argv[3] == "1"
LEVELS = ("junior", "middle", "senior", "staff")


def num(name):
    """Leading NN- prefix -> int for ordering; unnumbered sorts last."""
    p = name.split("-", 1)[0]
    return int(p) if p.isdigit() else 1 << 30


def subdirs(path):
    return sorted(d for d in os.listdir(path) if os.path.isdir(os.path.join(path, d)))


def is_flat(topic_dir):
    """A topic is flat when it holds level dirs directly instead of subtopics."""
    return any(d in LEVELS for d in subdirs(topic_dir))


# Enumerate every slot in learning-path order.
# A slot is (topic, subtopic|None) — the unit the scope rule orders.
slots = []
for topic in sorted((d for d in subdirs(ch) if d[0].isdigit()), key=num):
    td = os.path.join(ch, topic)
    if is_flat(td):
        slots.append((topic, None))
    else:
        for sub in sorted((d for d in subdirs(td) if d[0].isdigit()), key=num):
            slots.append((topic, sub))

# Parse the target, tolerating a trailing level and/or puzzle name.
parts = [p for p in target.split("/") if p]
if parts and parts[-1] in LEVELS:
    parts = parts[:-1]
elif len(parts) > 2 and parts[-2] in LEVELS:
    parts = parts[:-2]  # …/<level>/<puzzle>
if not parts or len(parts) > 2:
    sys.exit(f"slot must be <NN-topic>[/<MM-subtopic>][/<level>], got: {target}")

tt = parts[0]
ts = parts[1] if len(parts) == 2 else None
tkey = (num(tt), num(ts) if ts else -1)

if (tt, ts) not in slots:
    print(f"# warning: target slot not found on disk: {tt}/{ts or ''}", file=sys.stderr)

covered = [s for s in slots if (num(s[0]), num(s[1]) if s[1] else -1) <= tkey]

if count_only:
    print(len(covered))
else:
    for topic, sub in covered:
        path = f"{topic}/{sub}" if sub else topic
        marker = "  <-- TARGET" if (topic, sub) == (tt, ts) else ""
        print(f"{path}{marker}")
    print(
        f"# {len(covered)} slots covered (including target); "
        "all four levels of each are in scope",
        file=sys.stderr,
    )
PY
