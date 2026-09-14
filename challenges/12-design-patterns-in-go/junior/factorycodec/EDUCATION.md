# Codec Factory

## Intuition

A codec is two operations that must agree. Making the factory return them together
means "encoded with reverse, decoded with caesar" cannot be expressed — the type
system carries the invariant.

The other job the factory does here is normalisation. `Caesar` only ever sees a
shift in `0..25`, so its `Encode` needs no defensive arithmetic, and `Decode` is
just the mirror image.

## Approach

1. `Identity` returns its input.
2. `Reverse` builds the reversed byte slice; reversing is its own inverse.
3. `Caesar` shifts `a-z` and `A-Z` within their range; `Decode` shifts by `26-shift`.
4. `New` normalises the shift with a Euclidean modulus and switches on the name.
5. `RoundTrip` guards nil, then compares.

## Solution

```go
func (Identity) Encode(s string) string { return s }
func (Identity) Decode(s string) string { return s }

func (Reverse) Encode(s string) string {
	b := []byte(s)
	slices.Reverse(b)
	return string(b)
}
func (r Reverse) Decode(s string) string { return r.Encode(s) }

func (c Caesar) Encode(s string) string {
	b := []byte(s)
	for i, ch := range b {
		switch {
		case ch >= 'a' && ch <= 'z':
			b[i] = 'a' + (ch-'a'+byte(c.Shift))%26
		case ch >= 'A' && ch <= 'Z':
			b[i] = 'A' + (ch-'A'+byte(c.Shift))%26
		}
	}
	return string(b)
}

func (c Caesar) Decode(s string) string {
	return Caesar{Shift: (26 - c.Shift%26) % 26}.Encode(s)
}

func New(name string, shift int) Codec {
	switch name {
	case "identity":
		return Identity{}
	case "reverse":
		return Reverse{}
	case "caesar":
		return Caesar{Shift: ((shift % 26) + 26) % 26}
	default:
		return nil
	}
}

func RoundTrip(c Codec, s string) bool {
	if c == nil {
		return false
	}
	return c.Decode(c.Encode(s)) == s
}
```

## Walkthrough

`New("caesar", -23)`: `-23 % 26` is `-23` in Go, `+26` gives `3`, `% 26` keeps it at
`3`. The product is `Caesar{3}`, so `"abc"` encodes to `"def"` — identical to shift
29 and shift 3. Normalising at construction is what makes those three configurations
one behaviour.

`Caesar{3}.Decode` builds a `Caesar{23}` and encodes with it: shifting forward 3 then
forward 23 is a full turn of the alphabet, so the original comes back.

## Pitfalls

- `shift % 26` alone, leaving a negative shift that underflows the byte arithmetic.
- Reversing with `[]rune` and calling it byte-reversal — for ASCII they agree, and
  the round-trip test would hide the difference either way.
- Shifting every byte, so digits and punctuation become mojibake.
- Mixing cases: `'A' + (ch-'a'+shift)%26` compiles and produces nonsense.
- Returning `Identity{}` for an unknown name, silently shipping unencoded data.
- `RoundTrip` calling through a nil interface before checking it.
