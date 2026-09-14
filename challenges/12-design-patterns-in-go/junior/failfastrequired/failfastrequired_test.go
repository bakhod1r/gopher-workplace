package failfastrequired

import (
	"errors"
	"strings"
	"testing"
)

func TestOptionalZeroFieldsGetDefaults(t *testing.T) {
	job, err := NewJob("j1", "email", 0, 0)
	if err != nil {
		t.Fatalf("NewJob = %v, want no error", err)
	}
	if job.Attempts != DefaultAttempts || job.Priority != DefaultPriority {
		t.Errorf("job = %+v, want Attempts %d and Priority %d", *job, DefaultAttempts, DefaultPriority)
	}
	if job.ID != "j1" || job.Queue != "email" {
		t.Errorf("job = %+v, want ID j1 and Queue email", *job)
	}
}

func TestNonZeroOptionalFieldsAreKept(t *testing.T) {
	job, err := NewJob("j1", "email", 1, -2)
	if err != nil {
		t.Fatalf("NewJob = %v, want no error", err)
	}
	if job.Attempts != 1 || job.Priority != -2 {
		t.Errorf("job = %+v, want Attempts 1 and Priority -2: only zero means unset", *job)
	}
}

func TestMissingIDIsRefused(t *testing.T) {
	job, err := NewJob("", "email", 1, 1)
	if job != nil {
		t.Errorf("NewJob returned %+v, want nil when a required field is missing", *job)
	}

	var mfe *MissingFieldError
	if !errors.As(err, &mfe) {
		t.Fatalf("NewJob error = %v, want a *MissingFieldError", err)
	}
	if mfe.Field != "ID" {
		t.Errorf("missing field = %q, want %q", mfe.Field, "ID")
	}
}

func TestMissingQueueIsRefused(t *testing.T) {
	_, err := NewJob("j1", "", 1, 1)

	var mfe *MissingFieldError
	if !errors.As(err, &mfe) {
		t.Fatalf("NewJob error = %v, want a *MissingFieldError", err)
	}
	if mfe.Field != "Queue" {
		t.Errorf("missing field = %q, want %q", mfe.Field, "Queue")
	}
}

func TestFirstMissingRequiredFieldWins(t *testing.T) {
	_, err := NewJob("", "", 0, 0)

	var mfe *MissingFieldError
	if !errors.As(err, &mfe) {
		t.Fatalf("NewJob error = %v, want a *MissingFieldError", err)
	}
	if mfe.Field != "ID" {
		t.Errorf("missing field = %q, want %q: required fields are checked in declaration order", mfe.Field, "ID")
	}
}

func TestErrorMessageNamesTheField(t *testing.T) {
	err := (&MissingFieldError{Field: "Queue"}).Error()
	if !strings.Contains(err, "Queue") {
		t.Errorf("Error() = %q, want it to name the field", err)
	}
	if !strings.Contains(strings.ToLower(err), "required") {
		t.Errorf("Error() = %q, want it to say the field is required", err)
	}
}

func TestWhitespaceIsNotAMissingField(t *testing.T) {
	job, err := NewJob(" ", "email", 1, 1)
	if err != nil {
		t.Fatalf("NewJob(\" \") = %v, want no error: only the zero value is missing", err)
	}
	if job.ID != " " {
		t.Errorf("ID = %q, want %q unchanged", job.ID, " ")
	}
}
