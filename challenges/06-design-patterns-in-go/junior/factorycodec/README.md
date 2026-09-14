# Codec Factory

**Level:** junior  
**Topic:** 06-design-patterns-in-go — factory

## Context

The wire format is named in a config field. Encoding and decoding must always come
from the *same* implementation — pairing an encoder from one format with a decoder
from another is a class of bug worth designing away. A factory that returns both
halves as one `Codec` makes the mismatch impossible.

## Task

Implement the stub(s) in [factorycodec.go](factorycodec.go):

1. Implement `Identity`, `Reverse` and `Caesar` (`Encode` and `Decode` for each).
   `Caesar` shifts ASCII letters within their case and leaves other bytes alone.
2. Implement `New`: `"identity"`, `"reverse"`, `"caesar"` (with the shift normalised
   into `0..25`), and `nil` for anything else.
3. Implement `RoundTrip`: encode, decode, and report whether the original comes
   back — `false` for a nil codec.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  New("reverse", 0).Encode("abc")
Output: "cba"
```

**Example 2:**

```
Input:  New("caesar", 29).Encode("abc")
Output: "def"      // 29 normalises to 3
```

**Example 3:**

```
Input:  New("rot99", 0)
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Factory pattern** | Returning a matched pair of behaviours as one value removes a whole category of mismatch. |
| 2 | **Interfaces with several methods** | `Codec` binds encode and decode together, so the factory cannot hand out half a format. |
| 3 | **Configuration in the product** | `Caesar` carries its shift; the factory normalises it once at construction. |
| 4 | **byte vs rune** | ASCII letters can be shifted as bytes; other bytes must pass through untouched. |
| 5 | **Euclidean modulus** | Go's `%` keeps the sign, so a negative shift needs `((s % 26) + 26) % 26`. |
| 6 | **Round-tripping** | `Decode(Encode(x)) == x` is the property that makes a codec a codec. |

## Hint

`Decode` for `Caesar` is `Encode` with the shift the other way round.

## Validate

```bash
make verify
```
