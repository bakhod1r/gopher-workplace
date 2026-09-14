# The Name The Encoder Would Use

**Level:** middle
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A schema generator has to produce the same field names the JSON encoder will emit. Reading only the field name gets `ID` where the wire says `id`; reading only the tag drops the fields that have no tag at all.

## Task

Implement [jsonname.go](jsonname.go):

1. Return the name `encoding/json` would use for the field, and whether it is encoded.
2. No tag or an empty tag name means the field name; `"-"` alone means skipped.
3. Unexported fields are never encoded; the tag `"-,"` names the field `-`.

Replace the stub body in [jsonname.go](jsonname.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  `json:"id,omitempty"`
Output: "id", true
```

_Explanation:_ Options after the comma do not affect the name.

**Example 2:**

```
Input:  no tag, field Name
Output: "Name", true
```

**Example 3:**

```
Input:  `json:"-"`
Output: "", false
```

_Explanation:_ But `json:"-,"` names the field `-`.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **StructTag.Lookup** | Distinguishes an absent tag from a present but empty one — `Get` cannot. |
| 2 | **strings.Cut** | Splits at the first comma, giving the name and the options in one step. |
| 3 | **The "-," escape** | A lone dash skips; a dash followed by a comma is a literal name. |

## Hint

Three cases in order: unexported, no tag, then the tag's first comma-separated piece.

## Validate

```bash
make verify
```
