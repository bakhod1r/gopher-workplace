package facadeinit

import (
	"errors"
	"slices"
	"testing"
)

func TestBootStartsEverythingInOrder(t *testing.T) {
	sys, err := Boot()
	if err != nil {
		t.Fatalf("Boot() error = %v, want nil", err)
	}
	want := []string{"config", "database", "cache", "api"}
	if !slices.Equal(sys.Started(), want) {
		t.Errorf("Started() = %v, want %v", sys.Started(), want)
	}
}

func TestBootIsReady(t *testing.T) {
	sys, err := Boot()
	if err != nil {
		t.Fatalf("Boot() error = %v, want nil", err)
	}
	if !sys.Ready() {
		t.Errorf("Ready() = false after a successful Boot, want true")
	}
}

func TestZeroSystemIsNotReady(t *testing.T) {
	var sys System
	if sys.Ready() {
		t.Errorf("Ready() = true for a system that has started nothing, want false")
	}
}

func TestPartiallyStartedIsNotReady(t *testing.T) {
	var sys System
	if err := sys.StartConfig(); err != nil {
		t.Fatalf("StartConfig() error = %v", err)
	}
	if err := sys.StartDatabase(); err != nil {
		t.Fatalf("StartDatabase() error = %v", err)
	}
	if sys.Ready() {
		t.Errorf("Ready() = true with only config and database up, want false")
	}
}

func TestStartingOutOfOrderFails(t *testing.T) {
	var sys System
	if err := sys.StartCache(); !errors.Is(err, ErrNotReady) {
		t.Errorf("StartCache() before the database = %v, want ErrNotReady", err)
	}
	if len(sys.Started()) != 0 {
		t.Errorf("Started() = %v, want empty after a refused start", sys.Started())
	}
}

func TestBootsAreIndependent(t *testing.T) {
	a, _ := Boot()
	b, _ := Boot()
	if a == b {
		t.Fatal("Boot returned the same *System twice; each call must build a fresh one")
	}
	if len(a.Started()) != 4 || len(b.Started()) != 4 {
		t.Errorf("Started() lengths = %d, %d, want 4, 4", len(a.Started()), len(b.Started()))
	}
}
