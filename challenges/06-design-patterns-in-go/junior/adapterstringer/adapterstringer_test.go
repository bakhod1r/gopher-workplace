package adapterstringer

import (
	"fmt"
	"testing"
)

func TestMoneyStringDelegates(t *testing.T) {
	m := MoneyString{M: Money{Cents: 1234, Currency: "EUR"}}
	if got := m.String(); got != "12.34 EUR" {
		t.Errorf("String() = %q, want \"12.34 EUR\"", got)
	}
}

func TestMoneyStringSatisfiesStringer(t *testing.T) {
	var s fmt.Stringer = MoneyString{M: Money{Cents: 5}}
	if got := s.String(); got != "0.05 USD" {
		t.Errorf("String() = %q, want \"0.05 USD\"", got)
	}
}

func TestMoneyStringInFormatting(t *testing.T) {
	got := fmt.Sprintf("%v", MoneyString{M: Money{Cents: -5}})
	if got != "-0.05 USD" {
		t.Errorf("Sprintf = %q, want \"-0.05 USD\"", got)
	}
}

func TestStringerFunc(t *testing.T) {
	f := StringerFunc(func() string { return "computed" })
	if got := f.String(); got != "computed" {
		t.Errorf("String() = %q, want \"computed\"", got)
	}
	var s fmt.Stringer = f
	if got := fmt.Sprint(s); got != "computed" {
		t.Errorf("Sprint = %q, want \"computed\"", got)
	}
}

func TestStringerFuncIsCalledEachTime(t *testing.T) {
	n := 0
	f := StringerFunc(func() string {
		n++
		return fmt.Sprintf("call %d", n)
	})
	if got := f.String(); got != "call 1" {
		t.Errorf("first = %q, want \"call 1\"", got)
	}
	if got := f.String(); got != "call 2" {
		t.Errorf("second = %q, want \"call 2\"", got)
	}
}

func TestLabelled(t *testing.T) {
	l := Labelled{Label: "total", S: MoneyString{M: Money{Cents: 1234}}}
	if got := l.String(); got != "total: 12.34 USD" {
		t.Errorf("String() = %q, want \"total: 12.34 USD\"", got)
	}
}

func TestLabelledNil(t *testing.T) {
	if got := (Labelled{Label: "total"}).String(); got != "total: <nil>" {
		t.Errorf("String() = %q, want \"total: <nil>\"", got)
	}
}

func TestAdaptersCompose(t *testing.T) {
	inner := StringerFunc(func() string { return "x" })
	l := Labelled{Label: "a", S: Labelled{Label: "b", S: inner}}
	if got := l.String(); got != "a: b: x" {
		t.Errorf("String() = %q, want \"a: b: x\"", got)
	}
}

func TestAdapterDoesNotChangeTheAdaptee(t *testing.T) {
	m := Money{Cents: 999, Currency: "GBP"}
	_ = MoneyString{M: m}.String()
	if m.Cents != 999 || m.Currency != "GBP" {
		t.Errorf("adaptee = %+v, want it untouched", m)
	}
}
