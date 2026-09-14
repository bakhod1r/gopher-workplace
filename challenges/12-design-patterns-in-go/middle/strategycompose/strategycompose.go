// Package strategycompose — Gopher Workplace challenge.
package strategycompose

// Rule is a validation strategy: it reports what is wrong with a value, or "" when
// the value is acceptable.
type Rule func(s string) string

// NonEmpty rejects an empty string with "empty".
func NonEmpty(s string) string {
	// TODO(candidate): implement the rule.
	panic("not implemented")
}

// MaxLen returns a rule rejecting strings longer than n with "too long".
func MaxLen(n int) Rule {
	// TODO(candidate): return the rule.
	panic("not implemented")
}

// NoSpaces rejects a string containing a space with "has spaces".
func NoSpaces(s string) string {
	// TODO(candidate): implement the rule.
	panic("not implemented")
}

// All composes rules into one that reports the first complaint, in order.
//
// Nil members are skipped. Composing nothing yields a rule that accepts
// everything, and All must never return nil.
//
// Examples:
//
//	All(NonEmpty, MaxLen(3))("")     => "empty"
//	All(NonEmpty, MaxLen(3))("abcd") => "too long"
//	All()("anything")                => ""
func All(rules ...Rule) Rule {
	// TODO(candidate): return the composed rule.
	panic("not implemented")
}

// Any composes rules into one that accepts a value if *any* member accepts it.
//
// When every member complains, the first complaint is reported. Nil members are
// skipped. Composing nothing yields a rule that accepts everything.
//
// Examples:
//
//	Any(NoSpaces, MaxLen(3))("a b")   => ""        // MaxLen accepts it
//	Any(NoSpaces, MaxLen(3))("a b c") => "has spaces"
func Any(rules ...Rule) Rule {
	// TODO(candidate): return the composed rule.
	panic("not implemented")
}

// Not inverts a rule: it complains with msg when r accepts, and accepts otherwise.
// A nil rule accepts everything, so Not(nil) always complains.
func Not(r Rule, msg string) Rule {
	// TODO(candidate): return the inverted rule.
	panic("not implemented")
}
