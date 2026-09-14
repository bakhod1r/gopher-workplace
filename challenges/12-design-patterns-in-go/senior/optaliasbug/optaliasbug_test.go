package optaliasbug

import (
	"slices"
	"testing"
)

func TestNewBasics(t *testing.T) {
	j := New(WithName("build"), WithTags("ci", "linux"), WithEnv("GOOS", "linux"))
	if j.Name != "build" {
		t.Errorf("Name = %q, want \"build\"", j.Name)
	}
	if !slices.Equal(j.Tags, []string{"ci", "linux"}) {
		t.Errorf("Tags = %v, want [ci linux]", j.Tags)
	}
	if j.Env["GOOS"] != "linux" {
		t.Errorf("Env[GOOS] = %q, want \"linux\"", j.Env["GOOS"])
	}
}

func TestNewDefaults(t *testing.T) {
	j := New()
	if j.Name != "job" || j.Tags != nil || j.Env != nil {
		t.Errorf("New() = %+v, want {job [] map[]}", *j)
	}
}

func TestCallerMayMutateAfterBuild(t *testing.T) {
	tags := []string{"ci", "linux"}
	j := New(WithTags(tags...))

	tags[0] = "MUTATED"

	if !slices.Equal(j.Tags, []string{"ci", "linux"}) {
		t.Errorf("Tags = %v, want [ci linux]: the option must not alias the caller's slice", j.Tags)
	}
}

func TestOptionReusableAcrossJobs(t *testing.T) {
	tags := []string{"ci"}
	opt := WithTags(tags...)

	a := New(opt)
	b := New(opt)

	a.Tags[0] = "changed-a"

	if b.Tags[0] != "ci" {
		t.Errorf("b.Tags[0] = %q, want \"ci\": two jobs must not share one backing array", b.Tags[0])
	}
}

func TestBuiltJobIsIndependentOfLaterAppend(t *testing.T) {
	tags := make([]string, 2, 8) // spare capacity: append writes in place
	tags[0], tags[1] = "a", "b"

	j := New(WithTags(tags...))
	_ = append(tags, "c")
	tags[1] = "overwritten"

	if !slices.Equal(j.Tags, []string{"a", "b"}) {
		t.Errorf("Tags = %v, want [a b]", j.Tags)
	}
}

func TestEnvAccumulates(t *testing.T) {
	j := New(WithEnv("A", "1"), WithEnv("B", "2"))
	if len(j.Env) != 2 || j.Env["A"] != "1" || j.Env["B"] != "2" {
		t.Errorf("Env = %v, want map[A:1 B:2]", j.Env)
	}
}
