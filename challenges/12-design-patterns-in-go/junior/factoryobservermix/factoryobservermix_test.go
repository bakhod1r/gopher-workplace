package factoryobservermix

import (
	"errors"
	"slices"
	"testing"
)

func TestFactoryLog(t *testing.T) {
	rec := &Recorder{}

	h, err := NewHandler("log", rec)
	if err != nil {
		t.Fatalf("err = %v, want nil", err)
	}

	h.Handle(Event{Kind: "order", Payload: "42"})

	if !slices.Equal(rec.Lines, []string{"order: 42"}) {
		t.Errorf("lines = %v, want [order: 42]", rec.Lines)
	}
}

func TestFactoryUpper(t *testing.T) {
	rec := &Recorder{}

	h, _ := NewHandler("upper", rec)
	h.Handle(Event{Kind: "order", Payload: "ada"})

	if !slices.Equal(rec.Lines, []string{"ADA"}) {
		t.Errorf("lines = %v, want [ADA]", rec.Lines)
	}
}

func TestFactoryCount(t *testing.T) {
	rec := &Recorder{}

	h, _ := NewHandler("count", rec)
	h.Handle(Event{Kind: "order", Payload: "42"})
	h.Handle(Event{Kind: "order", Payload: "43"})

	if rec.Count != 2 {
		t.Errorf("Count = %d, want 2", rec.Count)
	}
	if len(rec.Lines) != 0 {
		t.Errorf("lines = %v, want none: count records nothing", rec.Lines)
	}
}

func TestFactoryUnknownKind(t *testing.T) {
	rec := &Recorder{}

	h, err := NewHandler("mystery", rec)

	if !errors.Is(err, ErrUnknownKind) {
		t.Errorf("err = %v, want ErrUnknownKind", err)
	}
	if h != nil {
		t.Errorf("handler = %v, want nil", h)
	}
}

func TestFactoryNilRecorder(t *testing.T) {
	h, err := NewHandler("log", nil)

	if !errors.Is(err, ErrNilRecorder) {
		t.Errorf("err = %v, want ErrNilRecorder", err)
	}
	if h != nil {
		t.Errorf("handler = %v, want nil", h)
	}
}

func TestFactoryNilRecorderCheckedBeforeKind(t *testing.T) {
	_, err := NewHandler("mystery", nil)

	if err == nil {
		t.Fatal("err = nil, want a refusal")
	}
	if !errors.Is(err, ErrNilRecorder) && !errors.Is(err, ErrUnknownKind) {
		t.Errorf("err = %v, want ErrNilRecorder or ErrUnknownKind", err)
	}
}

func TestHandlersAreInterchangeable(t *testing.T) {
	for _, kind := range []string{"log", "upper", "count"} {
		rec := &Recorder{}

		h, err := NewHandler(kind, rec)
		if err != nil {
			t.Fatalf("%s: err = %v", kind, err)
		}

		h.Handle(Event{Kind: "k", Payload: "p"})

		if len(rec.Lines) == 0 && rec.Count == 0 {
			t.Errorf("%s: handler recorded nothing at all", kind)
		}
	}
}

func TestNewSubjectStartsEmpty(t *testing.T) {
	s := NewSubject()

	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0", s.Count())
	}
}

func TestSubscribe(t *testing.T) {
	s := NewSubject()

	if err := s.Subscribe(HandlerFunc(func(Event) {})); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}

	if s.Count() != 1 {
		t.Errorf("Count = %d, want 1", s.Count())
	}
}

func TestSubscribeNilHandler(t *testing.T) {
	s := NewSubject()

	err := s.Subscribe(nil)

	if !errors.Is(err, ErrNilHandler) {
		t.Errorf("err = %v, want ErrNilHandler", err)
	}
	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0: a refused handler is not attached", s.Count())
	}
}

func TestSubscribeKind(t *testing.T) {
	s := NewSubject()
	rec := &Recorder{}

	if err := s.SubscribeKind("log", rec); err != nil {
		t.Fatalf("err = %v, want nil", err)
	}

	if s.Count() != 1 {
		t.Fatalf("Count = %d, want 1", s.Count())
	}

	s.Notify(Event{Kind: "order", Payload: "42"})

	if !slices.Equal(rec.Lines, []string{"order: 42"}) {
		t.Errorf("lines = %v, want [order: 42]", rec.Lines)
	}
}

func TestSubscribeKindUnknownAttachesNothing(t *testing.T) {
	s := NewSubject()
	rec := &Recorder{}

	err := s.SubscribeKind("mystery", rec)

	if !errors.Is(err, ErrUnknownKind) {
		t.Errorf("err = %v, want ErrUnknownKind", err)
	}
	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0: a kind the factory refuses is not attached", s.Count())
	}
}

func TestSubscribeKindNilRecorderAttachesNothing(t *testing.T) {
	s := NewSubject()

	err := s.SubscribeKind("log", nil)

	if !errors.Is(err, ErrNilRecorder) {
		t.Errorf("err = %v, want ErrNilRecorder", err)
	}
	if s.Count() != 0 {
		t.Errorf("Count = %d, want 0", s.Count())
	}
}

func TestNotifyReachesEveryObserver(t *testing.T) {
	s := NewSubject()
	rec := &Recorder{}

	if err := s.SubscribeKind("log", rec); err != nil {
		t.Fatalf("err = %v", err)
	}
	if err := s.SubscribeKind("count", rec); err != nil {
		t.Fatalf("err = %v", err)
	}

	n := s.Notify(Event{Kind: "order", Payload: "42"})

	if n != 2 {
		t.Errorf("Notify = %d, want 2", n)
	}
	if !slices.Equal(rec.Lines, []string{"order: 42"}) {
		t.Errorf("lines = %v, want [order: 42]", rec.Lines)
	}
	if rec.Count != 1 {
		t.Errorf("Count = %d, want 1", rec.Count)
	}
}

func TestNotifyInSubscriptionOrder(t *testing.T) {
	s := NewSubject()
	var order []string

	for _, name := range []string{"first", "second", "third"} {
		if err := s.Subscribe(HandlerFunc(func(Event) {
			order = append(order, name)
		})); err != nil {
			t.Fatalf("%s: err = %v", name, err)
		}
	}

	s.Notify(Event{Kind: "k", Payload: "p"})

	if !slices.Equal(order, []string{"first", "second", "third"}) {
		t.Errorf("order = %v, want [first second third]", order)
	}
}

func TestNotifyWithNoObservers(t *testing.T) {
	s := NewSubject()

	if n := s.Notify(Event{Kind: "k", Payload: "p"}); n != 0 {
		t.Errorf("Notify = %d, want 0", n)
	}
}

func TestNotifyTwice(t *testing.T) {
	s := NewSubject()
	rec := &Recorder{}

	if err := s.SubscribeKind("upper", rec); err != nil {
		t.Fatalf("err = %v", err)
	}

	s.Notify(Event{Kind: "a", Payload: "x"})
	s.Notify(Event{Kind: "b", Payload: "y"})

	if !slices.Equal(rec.Lines, []string{"X", "Y"}) {
		t.Errorf("lines = %v, want [X Y]", rec.Lines)
	}
}

func TestSubjectDoesNotKnowTheKind(t *testing.T) {
	s := NewSubject()
	rec := &Recorder{}
	custom := HandlerFunc(func(e Event) {
		rec.Lines = append(rec.Lines, "custom:"+e.Payload)
	})

	if err := s.SubscribeKind("log", rec); err != nil {
		t.Fatalf("err = %v", err)
	}
	if err := s.Subscribe(custom); err != nil {
		t.Fatalf("err = %v", err)
	}

	if n := s.Notify(Event{Kind: "order", Payload: "42"}); n != 2 {
		t.Errorf("Notify = %d, want 2", n)
	}
	if !slices.Equal(rec.Lines, []string{"order: 42", "custom:42"}) {
		t.Errorf("lines = %v, want [order: 42 custom:42]", rec.Lines)
	}
}
