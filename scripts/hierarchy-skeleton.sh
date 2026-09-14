#!/usr/bin/env bash
# hierarchy-skeleton.sh — regenerate challenges/HIERARCHY.md from the real tree.
#
# HIERARCHY.md is OUTPUT, not input: it is a listing of what is actually on
# disk. Run it after adding, renaming, or renumbering anything under
# challenges/. Idempotent; touches no puzzle.
#
# Layout it reports:  challenges/<NN-topic>/[<MM-subtopic>/]<level>/<puzzle>/
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

python3 - "$ROOT/challenges" <<'PY'
import pathlib, sys

ch = pathlib.Path(sys.argv[1])
LEVELS = ["junior", "middle", "senior", "staff"]


def num(p):
    head = p.name.split("-", 1)[0]
    return int(head) if head.isdigit() else 1 << 30


out = ["""# Challenges hierarchy

Generated listing of the real tree under `challenges/`. Topic is outermost and
its `NN` is the learning-path order; **level** (junior · middle · senior ·
staff) is the innermost dir, directly above each puzzle.

```
challenges/<NN-topic>/[<MM-subtopic>/]<level>/<puzzle>/
```

- A topic either splits into `MM-subtopic` dirs or holds the four level dirs
  directly. Both shapes appear below.
- Unauthored slots hold a `.keep`.
- Regenerate with `bash scripts/hierarchy-skeleton.sh` — this file is output,
  never hand-edited.
- Structure spec: [PLAN.md](PLAN.md). Authoring law: [GENERATION.md](GENERATION.md).
"""]

topics = sorted((p for p in ch.iterdir() if p.is_dir() and p.name[0].isdigit()), key=num)
out.append(f"**Topics:** {len(topics)}.\n")
out.append("---\n")

total = 0
for t in topics:
    subs = sorted((p for p in t.iterdir() if p.is_dir() and p.name[0].isdigit()), key=num)
    n = len(list(t.rglob("go.mod")))
    total += n
    out.append(f"## {t.name}")
    out.append(f"*{n} puzzles · {'subtopic shape' if subs else 'flat shape'}*\n")
    for name, base in ([(s.name, s) for s in subs] if subs else [(None, t)]):
        if name:
            out.append(f"### {name}")
        for lvl in LEVELS:
            d = base / lvl
            if not d.is_dir():
                continue
            names = sorted(p.name for p in d.iterdir() if p.is_dir())
            out.append(f"- **{lvl}** ({len(names)})")
            if names:
                out.append("  " + ", ".join(f"`{x}`" for x in names))
            else:
                out.append("  _(empty)_")
        out.append("")

out.append(f"---\n\n**Total puzzles:** {total}.")
(ch / "HIERARCHY.md").write_text("\n".join(out) + "\n")
print(f"wrote challenges/HIERARCHY.md — {len(topics)} topics, {total} puzzles")
PY
