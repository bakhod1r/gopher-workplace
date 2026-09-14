package factorytablebug

import (
	"errors"
	"strconv"
	"sync"
	"testing"
)

func echoCtor(prefix string) Constructor {
	return func() Handler { return EchoHandler{Prefix: prefix} }
}

func TestCreate(t *testing.T) {
	f := NewFactory()
	f.Register("echo", echoCtor("echo"))

	h, err := f.Create("echo")
	if err != nil {
		t.Fatalf("Create error = %v", err)
	}
	if got := h.Handle("x"); got != "echo:x" {
		t.Errorf("Handle = %q, want \"echo:x\"", got)
	}
}

func TestCreateUnknown(t *testing.T) {
	if _, err := NewFactory().Create("nope"); !errors.Is(err, ErrUnknownKind) {
		t.Errorf("error = %v, want ErrUnknownKind", err)
	}
}

func TestCreateMemoises(t *testing.T) {
	calls := 0
	f := NewFactory()
	f.Register("echo", func() Handler {
		calls++
		return EchoHandler{Prefix: "echo"}
	})

	for range 3 {
		if _, err := f.Create("echo"); err != nil {
			t.Fatalf("Create error = %v", err)
		}
	}
	if calls != 1 {
		t.Errorf("constructor ran %d times, want 1", calls)
	}
}

func TestRegisterReplaces(t *testing.T) {
	f := NewFactory()
	f.Register("echo", echoCtor("old"))
	if _, err := f.Create("echo"); err != nil {
		t.Fatalf("Create error = %v", err)
	}

	f.Register("echo", echoCtor("new"))
	h, err := f.Create("echo")
	if err != nil {
		t.Fatalf("Create error = %v", err)
	}
	if got := h.Handle("x"); got != "new:x" {
		t.Errorf("Handle = %q, want \"new:x\": re-registering must drop the cached product", got)
	}
}

// TestConcurrentCreateAndRegister is the graded test: requests create handlers
// while plugins register kinds. Run under -race (make test does).
func TestConcurrentCreateAndRegister(t *testing.T) {
	const workers, iters = 16, 200

	f := NewFactory()
	for i := range 4 {
		f.Register("k"+strconv.Itoa(i), echoCtor("k"+strconv.Itoa(i)))
	}

	var wg sync.WaitGroup

	for w := range workers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			kind := "k" + strconv.Itoa(id%4)
			for range iters {
				h, err := f.Create(kind)
				if err != nil {
					t.Errorf("Create(%q) error = %v", kind, err)
					return
				}
				if got, want := h.Handle("x"), kind+":x"; got != want {
					t.Errorf("Handle = %q, want %q", got, want)
					return
				}
			}
		}(w)
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range 50 {
			kind := "plugin" + strconv.Itoa(i)
			f.Register(kind, echoCtor(kind))
		}
	}()

	wg.Wait()

	if got := f.Kinds(); got != 54 {
		t.Errorf("Kinds = %d, want 54", got)
	}
}

func TestConcurrentCreateSameKind(t *testing.T) {
	f := NewFactory()
	f.Register("echo", echoCtor("echo"))

	var wg sync.WaitGroup
	for range 32 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := f.Create("echo"); err != nil {
				t.Errorf("Create error = %v", err)
			}
		}()
	}
	wg.Wait()
}
