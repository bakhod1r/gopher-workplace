package factorysharedinstancebug

import (
	"slices"
	"testing"
)

func TestNewSession(t *testing.T) {
	s := NewSession("ada")
	if s.User != "ada" || s.Len() != 0 {
		t.Errorf("session = %+v, want user ada with no items", *s)
	}
}

func TestSessionsAreDistinctValues(t *testing.T) {
	a := NewSession("ada")
	b := NewSession("bob")
	if a == b {
		t.Fatal("NewSession returned the same pointer twice")
	}
	if a.User != "ada" {
		t.Errorf("a.User = %q, want \"ada\": building b must not rewrite a", a.User)
	}
}

func TestItemsDoNotLeakBetweenSessions(t *testing.T) {
	a := NewSession("ada")
	a.Add("book")

	b := NewSession("bob")

	if b.Len() != 0 {
		t.Errorf("b has %d items, want 0", b.Len())
	}
	if a.Len() != 1 || !slices.Equal(a.Items, []string{"book"}) {
		t.Errorf("a.Items = %v, want [book]", a.Items)
	}
}

func TestInterleavedUse(t *testing.T) {
	a := NewSession("ada")
	b := NewSession("bob")

	a.Add("book")
	b.Add("pen")
	a.Add("lamp")

	if !slices.Equal(a.Items, []string{"book", "lamp"}) {
		t.Errorf("a.Items = %v, want [book lamp]", a.Items)
	}
	if !slices.Equal(b.Items, []string{"pen"}) {
		t.Errorf("b.Items = %v, want [pen]", b.Items)
	}
	if a.User != "ada" || b.User != "bob" {
		t.Errorf("users = %q, %q, want ada, bob", a.User, b.User)
	}
}

func TestNewCart(t *testing.T) {
	c := NewCart("ada", "book", "pen")
	if c.User != "ada" || !slices.Equal(c.Items, []string{"book", "pen"}) {
		t.Errorf("cart = %+v, want ada with [book pen]", *c)
	}
}

func TestTwoCarts(t *testing.T) {
	a := NewCart("ada", "book")
	b := NewCart("bob", "pen")

	if !slices.Equal(a.Items, []string{"book"}) {
		t.Errorf("a.Items = %v, want [book]", a.Items)
	}
	if !slices.Equal(b.Items, []string{"pen"}) {
		t.Errorf("b.Items = %v, want [pen]", b.Items)
	}
}

func TestManySessions(t *testing.T) {
	sessions := make([]*Session, 0, 5)
	for _, u := range []string{"a", "b", "c", "d", "e"} {
		s := NewSession(u)
		s.Add(u + "-item")
		sessions = append(sessions, s)
	}
	for i, u := range []string{"a", "b", "c", "d", "e"} {
		if sessions[i].User != u {
			t.Errorf("session %d user = %q, want %q", i, sessions[i].User, u)
		}
		if sessions[i].Len() != 1 {
			t.Errorf("session %d has %d items, want 1", i, sessions[i].Len())
		}
	}
}
