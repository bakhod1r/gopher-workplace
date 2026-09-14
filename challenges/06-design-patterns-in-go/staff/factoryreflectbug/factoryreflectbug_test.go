package factoryreflectbug

import (
	"errors"
	"testing"
)

var (
	sink    Event
	sinkErr error
)

func TestNewKinds(t *testing.T) {
	cases := []struct {
		kind string
		want string
	}{
		{"click", "click"},
		{"scroll", "scroll"},
		{"key", "key"},
	}
	for _, tc := range cases {
		e, err := New(tc.kind)
		if err != nil {
			t.Fatalf("New(%q) error = %v", tc.kind, err)
		}
		if e.Kind() != tc.want {
			t.Errorf("Kind = %q, want %q", e.Kind(), tc.want)
		}
	}
}

func TestNewReturnsTheRightConcreteType(t *testing.T) {
	e, err := New("click")
	if err != nil {
		t.Fatalf("New error = %v", err)
	}
	c, ok := e.(*Click)
	if !ok {
		t.Fatalf("New(\"click\") = %T, want *Click", e)
	}
	if c.X != 0 || c.Y != 0 {
		t.Errorf("event = %+v, want the zero value", *c)
	}
}

func TestNewUnknown(t *testing.T) {
	e, err := New("nope")
	if !errors.Is(err, ErrUnknownKind) {
		t.Errorf("error = %v, want ErrUnknownKind", err)
	}
	if e != nil {
		t.Errorf("event = %v, want nil", e)
	}
}

func TestEventsAreIndependent(t *testing.T) {
	a, _ := New("click")
	b, _ := New("click")
	if a == b {
		t.Fatal("New returned the same pointer twice")
	}
	a.(*Click).X = 7
	if b.(*Click).X != 0 {
		t.Errorf("b.X = %d, want 0", b.(*Click).X)
	}
}

// TestNewAllocatesOnce is the graded test: New runs per ingested event, so it may
// allocate the product and nothing more.
func TestNewAllocatesOnce(t *testing.T) {
	for _, kind := range []string{"click", "scroll", "key"} {
		got := testing.AllocsPerRun(100, func() { sink, sinkErr = New(kind) })
		if got > 1 {
			t.Errorf("New(%q): allocs = %.0f, want at most 1 (the event itself)", kind, got)
		}
	}
}

func TestUnknownKindDoesNotAllocate(t *testing.T) {
	got := testing.AllocsPerRun(100, func() { sink, sinkErr = New("nope") })
	if got > 0 {
		t.Errorf("New(\"nope\"): allocs = %.0f, want 0", got)
	}
}

func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		sink, sinkErr = New("click")
	}
}
