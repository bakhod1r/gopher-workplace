package optbuildermix

import (
	"slices"
	"testing"
)

func TestDefaults(t *testing.T) {
	s := NewBuilder("db").Build()

	if s.Host != "db" {
		t.Errorf("Host = %q, want db", s.Host)
	}
	if s.Port != DefaultPort {
		t.Errorf("Port = %d, want %d", s.Port, DefaultPort)
	}
	if s.MaxConns != DefaultMaxConns {
		t.Errorf("MaxConns = %d, want %d", s.MaxConns, DefaultMaxConns)
	}
	if s.TLS {
		t.Error("TLS = true, want false by default")
	}
	if len(s.Tags) != 0 {
		t.Errorf("Tags = %v, want none", s.Tags)
	}
}

func TestFluentSetters(t *testing.T) {
	s := NewBuilder("db").Port(5432).MaxConns(10).Build()

	if s.Port != 5432 {
		t.Errorf("Port = %d, want 5432", s.Port)
	}
	if s.MaxConns != 10 {
		t.Errorf("MaxConns = %d, want 10", s.MaxConns)
	}
}

func TestSettersReturnTheSameBuilder(t *testing.T) {
	b := NewBuilder("db")

	if b.Port(1) != b {
		t.Error("Port returned a different builder")
	}
	if b.MaxConns(1) != b {
		t.Error("MaxConns returned a different builder")
	}
	if b.With() != b {
		t.Error("With returned a different builder")
	}
}

func TestOptions(t *testing.T) {
	s := NewBuilder("db").With(WithPort(443), WithTLS()).Build()

	if s.Port != 443 {
		t.Errorf("Port = %d, want 443", s.Port)
	}
	if !s.TLS {
		t.Error("TLS = false, want true")
	}
}

func TestOptionsBeatSetters(t *testing.T) {
	s := NewBuilder("db").Port(5432).With(WithPort(443)).Build()

	if s.Port != 443 {
		t.Errorf("Port = %d, want 443: options are applied after the setters", s.Port)
	}
}

func TestOptionsFromSeveralWithCalls(t *testing.T) {
	s := NewBuilder("db").With(WithTLS()).With(WithPort(443)).Build()

	if !s.TLS || s.Port != 443 {
		t.Errorf("server = %+v, want TLS on and port 443", s)
	}
}

func TestOptionOrderIsPreserved(t *testing.T) {
	s := NewBuilder("db").With(WithPort(1)).With(WithPort(2), WithPort(3)).Build()

	if s.Port != 3 {
		t.Errorf("Port = %d, want 3: the last option applied wins", s.Port)
	}
}

func TestTagsAccumulate(t *testing.T) {
	s := NewBuilder("db").With(WithTag("a"), WithTag("b")).Build()

	if !slices.Equal(s.Tags, []string{"a", "b"}) {
		t.Errorf("Tags = %v, want [a b]", s.Tags)
	}
}

func TestNilOptionIsSkipped(t *testing.T) {
	s := NewBuilder("db").With(nil, WithPort(443), nil).Build()

	if s.Port != 443 {
		t.Errorf("Port = %d, want 443", s.Port)
	}
}

func TestOptionsAreValues(t *testing.T) {
	// An option can be stored and reused, which is the point of the style.
	secure := []Option{WithTLS(), WithPort(443)}

	first := NewBuilder("a").With(secure...).Build()
	second := NewBuilder("b").With(secure...).Build()

	if !first.TLS || first.Port != 443 {
		t.Errorf("first = %+v, want TLS on and port 443", first)
	}
	if !second.TLS || second.Port != 443 {
		t.Errorf("second = %+v, want TLS on and port 443", second)
	}
}

func TestBuildTwiceGivesSeparateServers(t *testing.T) {
	b := NewBuilder("db").Port(5432)

	first := b.Build()
	second := b.Build()

	if first == second {
		t.Fatal("Build returned the same server twice")
	}
	first.Port = 1
	if second.Port != 5432 {
		t.Errorf("second.Port = %d, want 5432: builds must be independent", second.Port)
	}
}

func TestBuildDoesNotConsumeTheBuilder(t *testing.T) {
	b := NewBuilder("db").With(WithTag("a"))

	first := b.Build()
	second := b.Build()

	if !slices.Equal(first.Tags, []string{"a"}) {
		t.Errorf("first tags = %v, want [a]", first.Tags)
	}
	if !slices.Equal(second.Tags, []string{"a"}) {
		t.Errorf("second tags = %v, want [a]: the second build must see the same options", second.Tags)
	}
}

func TestChainedInOneExpression(t *testing.T) {
	s := NewBuilder("db").
		Port(5432).
		MaxConns(25).
		With(WithTLS(), WithTag("primary")).
		Build()

	if s.Host != "db" || s.Port != 5432 || s.MaxConns != 25 || !s.TLS {
		t.Errorf("server = %+v", s)
	}
	if !slices.Equal(s.Tags, []string{"primary"}) {
		t.Errorf("Tags = %v, want [primary]", s.Tags)
	}
}
