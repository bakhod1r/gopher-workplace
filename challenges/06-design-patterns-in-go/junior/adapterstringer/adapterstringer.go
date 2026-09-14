// Package adapterstringer — Gopher Workplace challenge.
package adapterstringer

import "fmt"

// Money is a legacy type from the billing package. It has a Display method, but
// nothing that satisfies fmt.Stringer.
type Money struct {
	Cents    int
	Currency string
}

// Display renders the amount, e.g. "12.34 USD". Negative amounts keep the sign
// on the whole value: -5 cents renders as "-0.05 USD". An empty Currency renders
// as "USD".
func (m Money) Display() string {
	cur := m.Currency
	if cur == "" {
		cur = "USD"
	}
	sign := ""
	c := m.Cents
	if c < 0 {
		sign, c = "-", -c
	}
	return fmt.Sprintf("%s%d.%02d %s", sign, c/100, c%100, cur)
}

// MoneyString adapts Money to fmt.Stringer.
type MoneyString struct {
	M Money
}

// String implements fmt.Stringer.
func (m MoneyString) String() string {
	// TODO(candidate): delegate to the adaptee.
	panic("not implemented")
}

// StringerFunc adapts a plain function to fmt.Stringer, the way http.HandlerFunc
// adapts a function to http.Handler.
type StringerFunc func() string

// String implements fmt.Stringer.
func (f StringerFunc) String() string {
	// TODO(candidate): call the function.
	panic("not implemented")
}

// Labelled adapts any fmt.Stringer to another fmt.Stringer that prefixes
// "label: " to the result. A nil Stringer renders as label + ": <nil>".
type Labelled struct {
	Label string
	S     fmt.Stringer
}

// String implements fmt.Stringer.
//
// Examples:
//
//	Labelled{Label: "total", S: MoneyString{Money{Cents: 1234}}}.String()
//	  => "total: 12.34 USD"
//	Labelled{Label: "total"}.String()
//	  => "total: <nil>"
func (l Labelled) String() string {
	// TODO(candidate): render the label and the wrapped value.
	panic("not implemented")
}
