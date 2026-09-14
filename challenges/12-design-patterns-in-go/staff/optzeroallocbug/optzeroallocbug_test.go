package optzeroallocbug

import "testing"

var sink Config

func TestNewDefaults(t *testing.T) {
	got := New()
	want := Config{Host: "localhost", Port: 8080, MaxConns: 100}
	if got != want {
		t.Errorf("New() = %+v, want %+v", got, want)
	}
}

func TestNewAppliesOptions(t *testing.T) {
	got := New(WithHost("db"), WithPort(5432), WithMaxConns(20), WithTLS())
	want := Config{Host: "db", Port: 5432, MaxConns: 20, TLS: true}
	if got != want {
		t.Errorf("New(all) = %+v, want %+v", got, want)
	}
}

func TestOptionsOverrideDefaults(t *testing.T) {
	if got := New(WithPort(1), WithPort(2)); got.Port != 2 {
		t.Errorf("Port = %d, want 2", got.Port)
	}
}

func TestDefaultsSurviveEarlierCalls(t *testing.T) {
	_ = New(WithHost("first"), WithPort(1), WithMaxConns(1), WithTLS())
	got := New()
	want := Config{Host: "localhost", Port: 8080, MaxConns: 100}
	if got != want {
		t.Errorf("New() after a configured call = %+v, want %+v: the defaults must not be overwritten", got, want)
	}
}

func TestNewDoesNotAllocatePerOption(t *testing.T) {
	cases := []struct {
		name string
		fn   func()
	}{
		{"no options", func() { sink = New() }},
		{"one option", func() { sink = New(WithPort(9000)) }},
		{"four options", func() {
			sink = New(WithHost("db"), WithPort(5432), WithMaxConns(20), WithTLS())
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := testing.AllocsPerRun(200, tc.fn); got > 1 {
				t.Errorf("allocs = %.0f per call, want at most 1: New is on a per-request hot path, so the cost must not grow with the option list", got)
			}
		})
	}
}

func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		sink = New(WithHost("db"), WithPort(5432), WithTLS())
	}
}
