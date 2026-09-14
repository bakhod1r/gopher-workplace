package optlogger

import "testing"

func TestZeroValueIsUsable(t *testing.T) {
	var l Logger
	if got := l.Log(LevelInfo, "up"); got != "INFO: up" {
		t.Errorf("zero Logger.Log(LevelInfo, \"up\") = %q, want \"INFO: up\"", got)
	}
}

func TestNewDefaults(t *testing.T) {
	got := New()
	if (got != Logger{}) {
		t.Errorf("New() = %+v, want the zero Logger", got)
	}
}

func TestNewOptions(t *testing.T) {
	got := New(WithMin(LevelWarn), WithPrefix("api"))
	want := Logger{Min: LevelWarn, Prefix: "api"}
	if got != want {
		t.Errorf("New(...) = %+v, want %+v", got, want)
	}
}

func TestNewLastOptionWins(t *testing.T) {
	if got := New(WithPrefix("a"), WithPrefix("b")); got.Prefix != "b" {
		t.Errorf("Prefix = %q, want \"b\"", got.Prefix)
	}
}

func TestLogFiltersByLevel(t *testing.T) {
	l := New(WithMin(LevelWarn))
	if got := l.Log(LevelInfo, "chatty"); got != "" {
		t.Errorf("Log(LevelInfo) = %q, want \"\" (below the minimum)", got)
	}
	if got := l.Log(LevelWarn, "slow"); got != "WARN: slow" {
		t.Errorf("Log(LevelWarn) = %q, want \"WARN: slow\"", got)
	}
	if got := l.Log(LevelError, "boom"); got != "ERROR: boom" {
		t.Errorf("Log(LevelError) = %q, want \"ERROR: boom\"", got)
	}
}

func TestLogPrefix(t *testing.T) {
	l := New(WithPrefix("api"))
	if got := l.Log(LevelError, "boom"); got != "[api] ERROR: boom" {
		t.Errorf("Log = %q, want \"[api] ERROR: boom\"", got)
	}
}

func TestEmptyPrefixAddsNoBrackets(t *testing.T) {
	l := New(WithPrefix(""))
	if got := l.Log(LevelInfo, "up"); got != "INFO: up" {
		t.Errorf("Log = %q, want \"INFO: up\"", got)
	}
}

func TestOptionReusable(t *testing.T) {
	opt := WithMin(LevelError)
	a, b := New(opt), New(opt)
	if a.Min != LevelError || b.Min != LevelError {
		t.Errorf("Min = %v, %v, want ERROR, ERROR", a.Min, b.Min)
	}
}
