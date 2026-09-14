package optserver

import "testing"

func TestNewDefaults(t *testing.T) {
	got := New()
	want := Server{Host: "localhost", Port: 8080, MaxConns: 100, TLS: false}
	if *got != want {
		t.Errorf("New() = %+v, want %+v", *got, want)
	}
}

func TestNewSingleOption(t *testing.T) {
	got := New(WithPort(9000))
	want := Server{Host: "localhost", Port: 9000, MaxConns: 100, TLS: false}
	if *got != want {
		t.Errorf("New(WithPort(9000)) = %+v, want %+v", *got, want)
	}
}

func TestNewAllOptions(t *testing.T) {
	got := New(WithHost("db.internal"), WithPort(5432), WithMaxConns(20), WithTLS())
	want := Server{Host: "db.internal", Port: 5432, MaxConns: 20, TLS: true}
	if *got != want {
		t.Errorf("New(all) = %+v, want %+v", *got, want)
	}
}

func TestNewLastOptionWins(t *testing.T) {
	got := New(WithPort(1), WithPort(2), WithPort(3))
	if got.Port != 3 {
		t.Errorf("Port = %d, want 3 (options apply in order)", got.Port)
	}
}

func TestNewIndependentInstances(t *testing.T) {
	a := New(WithHost("a"))
	b := New(WithHost("b"))
	if a == b {
		t.Fatal("New returned the same pointer twice; each call must build a fresh Server")
	}
	if a.Host != "a" || b.Host != "b" {
		t.Errorf("hosts = %q, %q, want \"a\", \"b\"", a.Host, b.Host)
	}
}

func TestOptionIsReusable(t *testing.T) {
	tls := WithTLS()
	a := New(tls)
	b := New(tls)
	if !a.TLS || !b.TLS {
		t.Errorf("TLS = %v, %v, want true, true", a.TLS, b.TLS)
	}
}
