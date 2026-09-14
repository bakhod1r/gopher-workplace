# Bytes, Runes, And The Difference Between Them

## Intuition

A Go string is a sequence of bytes that is UTF-8 by convention. `len` reports the bytes it stores. A rune is a code point, encoded in one to four of those bytes, so the rune count is at most the byte count and is smaller for any non-ASCII text.

## Approach

1. `len(s)` for bytes.
2. `utf8.RuneCountInString(s)` for runes.
3. `len([]rune(s))` for the slice form.

## Solution

```go
import "unicode/utf8"

func Measure(s string) (bytes, runes, sliceLen int) {
	return len(s), utf8.RuneCountInString(s), len([]rune(s))
}
```

## Walkthrough

The second and third numbers always agree: `[]rune(s)` decodes the same code points that `RuneCountInString` counts. The difference is cost. `RuneCountInString` walks the bytes and counts; the conversion allocates a `[]rune` — four bytes per code point — and fills it. For a length check, the conversion is pure waste.

`"日本語"` is nine bytes and three runes, which is the whole lesson in one fixture. A truncation written as `s[:8]` cuts the third character in the middle and produces invalid UTF-8; the safe truncation walks runes, for example with `utf8.DecodeLastRuneInString` or by ranging and remembering the last valid boundary.

Note that a rune is still not a user-perceived character: an emoji with a skin-tone modifier is several code points, and so is `é` when written as `e` plus a combining accent.

## Pitfalls

- Slicing a string by a byte index computed from a character count.
- Converting to `[]rune` merely to count, allocating four bytes per character for a number.
- Assuming one rune is one column when laying out text; width is a third concept again.
