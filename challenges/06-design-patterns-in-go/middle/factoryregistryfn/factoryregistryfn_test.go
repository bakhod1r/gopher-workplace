package factoryregistryfn

import (
	"errors"
	"slices"
	"testing"
)

type fake struct {
	kind   string
	config string
	sent   []string
}

func (f *fake) Notify(msg string) error {
	f.sent = append(f.sent, msg)
	return nil
}

func (f *fake) Kind() string { return f.kind }

func ctor(kind string) Constructor {
	return func(config string) (Notifier, error) {
		return &fake{kind: kind, config: config}, nil
	}
}

func TestRegisterAndCreate(t *testing.T) {
	r := NewRegistry()
	if err := r.Register("email", ctor("email")); err != nil {
		t.Fatalf("Register error = %v", err)
	}

	n, err := r.Create("email", "ops@example.com")
	if err != nil {
		t.Fatalf("Create error = %v", err)
	}
	if n.Kind() != "email" {
		t.Errorf("Kind = %q, want \"email\"", n.Kind())
	}
	if got := n.(*fake).config; got != "ops@example.com" {
		t.Errorf("config = %q, want \"ops@example.com\"", got)
	}
}

func TestCreateUnknown(t *testing.T) {
	n, err := NewRegistry().Create("sms", "")
	if n != nil {
		t.Errorf("notifier = %v, want nil", n)
	}
	if !errors.Is(err, ErrUnknownKind) {
		t.Errorf("error = %v, want ErrUnknownKind", err)
	}
}

func TestRegisterRejects(t *testing.T) {
	r := NewRegistry()
	if err := r.Register("", ctor("x")); !errors.Is(err, ErrEmptyKind) {
		t.Errorf("error = %v, want ErrEmptyKind", err)
	}
	if err := r.Register("nil", nil); !errors.Is(err, ErrNilFactory) {
		t.Errorf("error = %v, want ErrNilFactory", err)
	}
	if len(r.Kinds()) != 0 {
		t.Errorf("Kinds = %v, want none", r.Kinds())
	}
}

func TestDuplicateKeepsTheFirst(t *testing.T) {
	r := NewRegistry()
	_ = r.Register("email", ctor("first"))
	if err := r.Register("email", ctor("second")); !errors.Is(err, ErrDuplicate) {
		t.Fatalf("error = %v, want ErrDuplicate", err)
	}
	n, _ := r.Create("email", "")
	if n.Kind() != "first" {
		t.Errorf("Kind = %q, want \"first\": the original registration must survive", n.Kind())
	}
}

func TestKindsSorted(t *testing.T) {
	r := NewRegistry()
	for _, k := range []string{"webhook", "email", "sms"} {
		if err := r.Register(k, ctor(k)); err != nil {
			t.Fatalf("Register(%q) error = %v", k, err)
		}
	}
	if got := r.Kinds(); !slices.Equal(got, []string{"email", "sms", "webhook"}) {
		t.Errorf("Kinds = %v, want [email sms webhook]", got)
	}
}

func TestConstructorErrorIsForwarded(t *testing.T) {
	boom := errors.New("bad address")
	r := NewRegistry()
	_ = r.Register("email", func(string) (Notifier, error) { return nil, boom })

	n, err := r.Create("email", "nope")
	if !errors.Is(err, boom) {
		t.Errorf("error = %v, want the constructor's error", err)
	}
	if n != nil {
		t.Errorf("notifier = %v, want nil", n)
	}
}

func TestCreateBuildsAFreshProduct(t *testing.T) {
	r := NewRegistry()
	_ = r.Register("email", ctor("email"))

	a, _ := r.Create("email", "a")
	b, _ := r.Create("email", "b")
	_ = a.Notify("hello")

	if len(b.(*fake).sent) != 0 {
		t.Error("two products share state; each Create must build a new one")
	}
}

func TestCreateAll(t *testing.T) {
	r := NewRegistry()
	_ = r.Register("email", ctor("email"))
	_ = r.Register("sms", ctor("sms"))

	got, err := r.CreateAll(map[string]string{"sms": "+1", "email": "ops@example.com"})
	if err != nil {
		t.Fatalf("CreateAll error = %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d notifiers, want 2", len(got))
	}
	if got[0].Kind() != "email" || got[1].Kind() != "sms" {
		t.Errorf("order = %q, %q, want email, sms (sorted by kind)", got[0].Kind(), got[1].Kind())
	}
}

func TestCreateAllStopsAtFirstFailure(t *testing.T) {
	r := NewRegistry()
	_ = r.Register("email", ctor("email"))

	got, err := r.CreateAll(map[string]string{"email": "a", "zzz": "b"})
	if !errors.Is(err, ErrUnknownKind) {
		t.Errorf("error = %v, want ErrUnknownKind", err)
	}
	if len(got) != 1 || got[0].Kind() != "email" {
		t.Errorf("got %v, want the notifiers built before the failure", got)
	}
}

func TestCreateAllEmpty(t *testing.T) {
	got, err := NewRegistry().CreateAll(nil)
	if err != nil || len(got) != 0 {
		t.Errorf("CreateAll(nil) = %v, %v, want empty, nil", got, err)
	}
}

func TestRegistriesAreIndependent(t *testing.T) {
	a, b := NewRegistry(), NewRegistry()
	_ = a.Register("email", ctor("email"))
	if _, err := b.Create("email", ""); !errors.Is(err, ErrUnknownKind) {
		t.Error("a registration leaked into another registry")
	}
}
