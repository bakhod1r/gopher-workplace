package strategycompose

import "testing"

func TestBaseRules(t *testing.T) {
	if got := NonEmpty(""); got != "empty" {
		t.Errorf("NonEmpty(\"\") = %q, want \"empty\"", got)
	}
	if got := NonEmpty("x"); got != "" {
		t.Errorf("NonEmpty(\"x\") = %q, want \"\"", got)
	}
	if got := MaxLen(3)("abcd"); got != "too long" {
		t.Errorf("MaxLen(3)(\"abcd\") = %q, want \"too long\"", got)
	}
	if got := MaxLen(3)("abc"); got != "" {
		t.Errorf("MaxLen(3)(\"abc\") = %q, want \"\"", got)
	}
	if got := NoSpaces("a b"); got != "has spaces" {
		t.Errorf("NoSpaces(\"a b\") = %q, want \"has spaces\"", got)
	}
}

func TestAllReportsFirstComplaint(t *testing.T) {
	r := All(NonEmpty, MaxLen(3), NoSpaces)
	if got := r(""); got != "empty" {
		t.Errorf("All(...)(\"\") = %q, want \"empty\"", got)
	}
	if got := r("abcd"); got != "too long" {
		t.Errorf("All(...)(\"abcd\") = %q, want \"too long\"", got)
	}
	if got := r("a b"); got != "has spaces" {
		t.Errorf("All(...)(\"a b\") = %q, want \"has spaces\"", got)
	}
	if got := r("abc"); got != "" {
		t.Errorf("All(...)(\"abc\") = %q, want \"\"", got)
	}
}

func TestAllStopsAtFirstFailure(t *testing.T) {
	ran := false
	spy := func(string) string {
		ran = true
		return ""
	}
	if got := All(NonEmpty, Rule(spy))(""); got != "empty" {
		t.Fatalf("got %q, want \"empty\"", got)
	}
	if ran {
		t.Error("rule after the failing one still ran")
	}
}

func TestAllEmptyAcceptsEverything(t *testing.T) {
	r := All()
	if r == nil {
		t.Fatal("All() = nil, want a usable rule")
	}
	if got := r(""); got != "" {
		t.Errorf("All()(\"\") = %q, want \"\"", got)
	}
}

func TestAllSkipsNilMembers(t *testing.T) {
	if got := All(nil, NonEmpty, nil)(""); got != "empty" {
		t.Errorf("got %q, want \"empty\"", got)
	}
	if got := All(nil, NonEmpty)("x"); got != "" {
		t.Errorf("got %q, want \"\"", got)
	}
}

func TestAnyAcceptsWhenOneAccepts(t *testing.T) {
	r := Any(NoSpaces, MaxLen(3))
	if got := r("a b"); got != "" {
		t.Errorf("Any(...)(\"a b\") = %q, want \"\" (MaxLen accepts it)", got)
	}
	if got := r("abc"); got != "" {
		t.Errorf("Any(...)(\"abc\") = %q, want \"\"", got)
	}
}

func TestAnyReportsFirstComplaintWhenAllFail(t *testing.T) {
	if got := Any(NoSpaces, MaxLen(3))("a b c"); got != "has spaces" {
		t.Errorf("got %q, want \"has spaces\"", got)
	}
}

func TestAnyEmptyAcceptsEverything(t *testing.T) {
	r := Any()
	if r == nil {
		t.Fatal("Any() = nil, want a usable rule")
	}
	if got := r("anything"); got != "" {
		t.Errorf("Any()(...) = %q, want \"\"", got)
	}
}

func TestNot(t *testing.T) {
	mustHaveSpace := Not(NoSpaces, "needs a space")
	if got := mustHaveSpace("a b"); got != "" {
		t.Errorf("got %q, want \"\"", got)
	}
	if got := mustHaveSpace("ab"); got != "needs a space" {
		t.Errorf("got %q, want \"needs a space\"", got)
	}
}

func TestNotOfNilAlwaysComplains(t *testing.T) {
	if got := Not(nil, "nope")("anything"); got != "nope" {
		t.Errorf("got %q, want \"nope\"", got)
	}
}

func TestCompositionNests(t *testing.T) {
	r := All(NonEmpty, Any(NoSpaces, MaxLen(10)))
	if got := r(""); got != "empty" {
		t.Errorf("got %q, want \"empty\"", got)
	}
	if got := r("hello"); got != "" {
		t.Errorf("got %q, want \"\" (no spaces, so Any accepts)", got)
	}
	if got := r("a b"); got != "" {
		t.Errorf("got %q, want \"\" (has spaces, but short enough for MaxLen(10))", got)
	}
	if got := r("hello there world"); got != "has spaces" {
		t.Errorf("got %q, want \"has spaces\" (both members complain)", got)
	}
}
