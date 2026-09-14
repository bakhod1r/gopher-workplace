// Package factorycodec — Gopher Workplace challenge.
package factorycodec

// Codec is what the factory produces: a matching encoder and decoder.
type Codec interface {
	Encode(s string) string
	Decode(s string) string
	Name() string
}

// Identity passes text through unchanged.
type Identity struct{}

// Encode implements Codec.
func (Identity) Encode(s string) string {
	// TODO(candidate): pass through.
	panic("not implemented")
}

// Decode implements Codec.
func (Identity) Decode(s string) string {
	// TODO(candidate): pass through.
	panic("not implemented")
}

// Name implements Codec.
func (Identity) Name() string { return "identity" }

// Reverse reverses the bytes of the text.
type Reverse struct{}

// Encode implements Codec.
func (Reverse) Encode(s string) string {
	// TODO(candidate): reverse the bytes.
	panic("not implemented")
}

// Decode implements Codec.
func (Reverse) Decode(s string) string {
	// TODO(candidate): reverse back.
	panic("not implemented")
}

// Name implements Codec.
func (Reverse) Name() string { return "reverse" }

// Caesar shifts every ASCII letter by Shift, wrapping within its case. Other
// bytes are left alone.
type Caesar struct{ Shift int }

// Encode implements Codec.
func (c Caesar) Encode(s string) string {
	// TODO(candidate): shift letters forward.
	panic("not implemented")
}

// Decode implements Codec.
func (c Caesar) Decode(s string) string {
	// TODO(candidate): shift letters back.
	panic("not implemented")
}

// Name implements Codec.
func (Caesar) Name() string { return "caesar" }

// New builds a Codec by name.
//
// "identity" and "reverse" take no configuration; "caesar" uses shift, normalised
// into 0..25. An unknown name yields nil.
//
// Examples:
//
//	New("reverse", 0).Encode("abc")  => "cba"
//	New("caesar", 3).Encode("xyz")   => "abc"
//	New("rot99", 0)                  => nil
func New(name string, shift int) Codec {
	// TODO(candidate): build the right codec, or nil.
	panic("not implemented")
}

// RoundTrip reports whether decoding an encoded value gives the original back.
// A nil codec reports false.
func RoundTrip(c Codec, s string) bool {
	// TODO(candidate): encode, decode, compare.
	panic("not implemented")
}
