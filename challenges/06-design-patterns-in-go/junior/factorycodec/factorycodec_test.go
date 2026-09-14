package factorycodec

import "testing"

func TestIdentity(t *testing.T) {
	c := Identity{}
	if got := c.Encode("abc"); got != "abc" {
		t.Errorf("Encode = %q, want \"abc\"", got)
	}
	if got := c.Decode("abc"); got != "abc" {
		t.Errorf("Decode = %q, want \"abc\"", got)
	}
}

func TestReverse(t *testing.T) {
	c := Reverse{}
	if got := c.Encode("abc"); got != "cba" {
		t.Errorf("Encode = %q, want \"cba\"", got)
	}
	if got := c.Decode("cba"); got != "abc" {
		t.Errorf("Decode = %q, want \"abc\"", got)
	}
	if got := c.Encode(""); got != "" {
		t.Errorf("Encode(\"\") = %q, want \"\"", got)
	}
}

func TestCaesar(t *testing.T) {
	c := Caesar{Shift: 3}
	if got := c.Encode("abc"); got != "def" {
		t.Errorf("Encode = %q, want \"def\"", got)
	}
	if got := c.Encode("xyz"); got != "abc" {
		t.Errorf("Encode = %q, want \"abc\" (wraps within the alphabet)", got)
	}
	if got := c.Encode("XYZ"); got != "ABC" {
		t.Errorf("Encode = %q, want \"ABC\" (case is preserved)", got)
	}
	if got := c.Decode("def"); got != "abc" {
		t.Errorf("Decode = %q, want \"abc\"", got)
	}
}

func TestCaesarLeavesNonLettersAlone(t *testing.T) {
	c := Caesar{Shift: 5}
	if got := c.Encode("a-1 b"); got != "f-1 g" {
		t.Errorf("Encode = %q, want \"f-1 g\"", got)
	}
}

func TestNewIdentity(t *testing.T) {
	c := New("identity", 0)
	if c == nil || c.Name() != "identity" {
		t.Fatalf("New(\"identity\") = %v, want an identity codec", c)
	}
	if got := c.Encode("abc"); got != "abc" {
		t.Errorf("Encode = %q, want \"abc\"", got)
	}
}

func TestNewReverse(t *testing.T) {
	c := New("reverse", 0)
	if c == nil || c.Name() != "reverse" {
		t.Fatalf("New(\"reverse\") = %v, want a reverse codec", c)
	}
	if got := c.Encode("abc"); got != "cba" {
		t.Errorf("Encode = %q, want \"cba\"", got)
	}
}

func TestNewCaesarNormalisesShift(t *testing.T) {
	cases := []struct {
		shift int
		want  string
	}{
		{3, "def"},
		{29, "def"},  // 29 mod 26 == 3
		{-23, "def"}, // -23 mod 26 == 3
		{0, "abc"},
		{26, "abc"},
	}
	for _, tc := range cases {
		c := New("caesar", tc.shift)
		if c == nil {
			t.Fatalf("New(\"caesar\", %d) = nil", tc.shift)
		}
		if got := c.Encode("abc"); got != tc.want {
			t.Errorf("shift %d: Encode = %q, want %q", tc.shift, got, tc.want)
		}
	}
}

func TestNewUnknown(t *testing.T) {
	if c := New("rot99", 0); c != nil {
		t.Errorf("New(\"rot99\") = %v, want nil", c)
	}
}

func TestRoundTrip(t *testing.T) {
	for _, name := range []string{"identity", "reverse", "caesar"} {
		c := New(name, 7)
		if !RoundTrip(c, "Hello, World! 123") {
			t.Errorf("%s: round trip failed", name)
		}
	}
}

func TestRoundTripNilCodec(t *testing.T) {
	if RoundTrip(nil, "abc") {
		t.Error("RoundTrip(nil, …) = true, want false")
	}
}

func TestProductsSatisfyCodec(t *testing.T) {
	var _ Codec = Identity{}
	var _ Codec = Reverse{}
	var _ Codec = Caesar{}
}
