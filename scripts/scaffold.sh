#!/usr/bin/env bash
# scaffold.sh — materialize a puzzle from _template/, pre-loaded with the
# covered set so the author reuses earlier topics (spiral rule, GENERATION.md §5c).
#
# Layout: challenges/<NN-topic>/[<MM-subtopic>/]<level>/<name>/
# The subtopic segment is optional — flat topics (03, 04, 06, 07, 08) go
# straight from topic to level.
#
# Usage:
#   scripts/scaffold.sh <NN-topic>[/<MM-subtopic>]/<level> <name> <Func> [Title]
# Examples:
#   scripts/scaffold.sh 05-concurrency/02-channels/staff fanin FanIn "Fan-In"
#   scripts/scaffold.sh 04-generics/junior mapkeys MapKeys "Map Keys"
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
CH="$ROOT/challenges"
TMPL="$CH/_template"

SLOT="${1:-}"; NAME="${2:-}"; FUNC="${3:-}"; TITLE="${4:-$NAME}"
usage() {
  echo "usage: scripts/scaffold.sh <NN-topic>[/<MM-subtopic>]/<level> <name> <Func> [Title]" >&2
  exit 2
}
[[ -n "$SLOT" && -n "$NAME" && -n "$FUNC" ]] || usage
SLOT="${SLOT#challenges/}"; SLOT="${SLOT%/}"

# Split the slot: the LAST segment is the level, the first is the topic, and
# anything between is the optional subtopic.
IFS='/' read -r -a SEG <<< "$SLOT"
case "${#SEG[@]}" in
  2) TOPIC="${SEG[0]}"; SUBTOPIC="";           LEVEL="${SEG[1]}" ;;
  3) TOPIC="${SEG[0]}"; SUBTOPIC="${SEG[1]}";  LEVEL="${SEG[2]}" ;;
  *) echo "bad slot: $SLOT (want <topic>/<level> or <topic>/<subtopic>/<level>)" >&2; exit 2 ;;
esac

case "$LEVEL" in
  junior|middle|senior|staff) ;;
  *) echo "bad level: '$LEVEL' — want junior|middle|senior|staff (it is the LAST path segment)" >&2; exit 2 ;;
esac
[[ -d "$CH/$TOPIC" ]] || { echo "unknown topic: $TOPIC" >&2; exit 2; }
if [[ -n "$SUBTOPIC" && ! -d "$CH/$TOPIC/$SUBTOPIC" ]]; then
  echo "unknown subtopic: $TOPIC/$SUBTOPIC" >&2; exit 2
fi

PKG="$(echo "$NAME" | tr -d '-' | tr '[:upper:]' '[:lower:]')"
DEST="$CH/$SLOT/$NAME"
if [[ -e "$DEST" ]]; then echo "refuse: $DEST already exists" >&2; exit 1; fi

# Covered set for this slot (target included). Level does not affect scope.
COVERED="$("$ROOT/scripts/coverage.sh" "$TOPIC${SUBTOPIC:+/$SUBTOPIC}" || true)"

# Module path: the subtopic segment collapses away for a flat topic.
MODPATH="github.com/gopher-workplace/challenges/$SLOT/$NAME"

mkdir -p "$DEST"
sed_all() { sed -e "s|{{LEVEL}}|$LEVEL|g" -e "s|{{TOPIC}}|$TOPIC|g" \
  -e "s|{{SUBTOPIC}}|$SUBTOPIC|g" -e "s|{{NAME}}|$NAME|g" \
  -e "s|{{PKG}}|$PKG|g" -e "s|{{FUNC}}|$FUNC|g" -e "s|{{TITLE}}|$TITLE|g" "$1"; }

printf 'module %s\n\ngo 1.26\n' "$MODPATH" > "$DEST/go.mod"
cp       "$TMPL/Makefile"           "$DEST/Makefile"
sed_all "$TMPL/puzzle.go.tmpl"     > "$DEST/$NAME.go"
sed_all "$TMPL/puzzle_test.go.tmpl">  "$DEST/${NAME}_test.go"
sed_all "$TMPL/README.tmpl.md"     > "$DEST/README.md"

# inject covered set as an author reference block (COVERED.txt) — not shipped code
{
  echo "# Covered set for $SLOT — concepts this puzzle MAY use and SHOULD reuse."
  echo "# Target is the last line. Level sets pressure/depth, not scope."
  echo "# Delete this file before finishing."
  echo "$COVERED"
} > "$DEST/COVERED.txt"

# drop the slot's .keep now that it is authored
rm -f "$CH/$SLOT/.keep"

echo "scaffolded: challenges/$SLOT/$NAME"
echo "  module:  $MODPATH"
echo "  covered: $(echo "$COVERED" | grep -c . ) slots (see COVERED.txt)"
echo "  next: stage the red state in $NAME.go, write red tests, fill README,"
echo "        then 'make -C $DEST verify' and delete COVERED.txt"
