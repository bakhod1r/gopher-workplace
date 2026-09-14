package adapterfuncsig

import (
	"errors"
	"testing"
)

func store() MapStore {
	return MapStore{Data: map[string]string{
		"users/1":  "ada",
		"users/2":  "bob",
		"cache/1":  "cached-ada",
		"broken/1": "x",
	}}
}

type errStore struct{ err error }

func (e errStore) Fetch(string, string) (string, error) { return "", e.err }

func TestHandlerFunc(t *testing.T) {
	var h Handler = HandlerFunc(func(req string) (string, error) { return "hi " + req, nil })
	got, err := h.Handle("ada")
	if got != "hi ada" || err != nil {
		t.Errorf("Handle = %q, %v, want \"hi ada\", nil", got, err)
	}
}

func TestHandlerFuncForwardsErrors(t *testing.T) {
	want := errors.New("boom")
	h := HandlerFunc(func(string) (string, error) { return "", want })
	if _, err := h.Handle("x"); !errors.Is(err, want) {
		t.Errorf("error = %v, want boom", err)
	}
}

func TestBucketHandler(t *testing.T) {
	h := BucketHandler(store(), "users")
	got, err := h.Handle("1")
	if got != "ada" || err != nil {
		t.Errorf("Handle = %q, %v, want \"ada\", nil", got, err)
	}
}

func TestBucketHandlerMissing(t *testing.T) {
	h := BucketHandler(store(), "users")
	if _, err := h.Handle("999"); !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestBucketHandlerBindsItsBucket(t *testing.T) {
	users := BucketHandler(store(), "users")
	cache := BucketHandler(store(), "cache")

	if got, _ := users.Handle("1"); got != "ada" {
		t.Errorf("users = %q, want \"ada\"", got)
	}
	if got, _ := cache.Handle("1"); got != "cached-ada" {
		t.Errorf("cache = %q, want \"cached-ada\"", got)
	}
}

func TestNilStore(t *testing.T) {
	if _, err := BucketHandler(nil, "users").Handle("1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestFallbackUsesPrimaryWhenItAnswers(t *testing.T) {
	h := Fallback(BucketHandler(store(), "cache"), BucketHandler(store(), "users"))
	got, err := h.Handle("1")
	if got != "cached-ada" || err != nil {
		t.Errorf("Handle = %q, %v, want \"cached-ada\", nil", got, err)
	}
}

func TestFallbackFallsBackOnNotFound(t *testing.T) {
	h := Fallback(BucketHandler(store(), "cache"), BucketHandler(store(), "users"))
	got, err := h.Handle("2")
	if got != "bob" || err != nil {
		t.Errorf("Handle = %q, %v, want \"bob\", nil", got, err)
	}
}

func TestFallbackDoesNotMaskOtherErrors(t *testing.T) {
	boom := errors.New("disk on fire")
	secondaryCalled := false
	secondary := HandlerFunc(func(string) (string, error) {
		secondaryCalled = true
		return "should not be used", nil
	})

	h := Fallback(BucketHandler(errStore{err: boom}, "users"), secondary)
	if _, err := h.Handle("1"); !errors.Is(err, boom) {
		t.Errorf("error = %v, want the primary's error", err)
	}
	if secondaryCalled {
		t.Error("secondary ran after a non-ErrNotFound failure")
	}
}

func TestFallbackBothMissing(t *testing.T) {
	h := Fallback(BucketHandler(store(), "cache"), BucketHandler(store(), "users"))
	if _, err := h.Handle("999"); !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
}

func TestFallbackNilHandlers(t *testing.T) {
	if _, err := Fallback(nil, nil).Handle("1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want ErrNotFound", err)
	}
	h := Fallback(nil, BucketHandler(store(), "users"))
	if got, err := h.Handle("1"); got != "ada" || err != nil {
		t.Errorf("Handle = %q, %v, want \"ada\", nil", got, err)
	}
}

func TestFallbackNests(t *testing.T) {
	h := Fallback(BucketHandler(store(), "cache"), Fallback(BucketHandler(store(), "nope"), BucketHandler(store(), "users")))
	if got, err := h.Handle("2"); got != "bob" || err != nil {
		t.Errorf("Handle = %q, %v, want \"bob\", nil", got, err)
	}
}
