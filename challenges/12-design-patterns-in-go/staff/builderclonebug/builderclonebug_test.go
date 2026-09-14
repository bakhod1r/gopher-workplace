package builderclonebug

import (
	"slices"
	"strconv"
	"sync"
	"testing"
)

func template() *Builder {
	return NewBuilder().Name("base").Stage("fetch").Stage("verify").Env("MODE", "prod")
}

func TestCloneCopiesEverything(t *testing.T) {
	got := template().Clone().Build()
	if got.Name != "base" || !slices.Equal(got.Stages, []string{"fetch", "verify"}) || got.Env["MODE"] != "prod" {
		t.Errorf("Clone().Build() = %+v, want the template's contents", got)
	}
}

func TestCloneStagesAreIndependent(t *testing.T) {
	base := template()
	c := base.Clone().Stage("deploy")

	if got := base.Build(); !slices.Equal(got.Stages, []string{"fetch", "verify"}) {
		t.Errorf("template stages = %v, want [fetch verify]: the clone leaked into the template", got.Stages)
	}
	if got := c.Build(); !slices.Equal(got.Stages, []string{"fetch", "verify", "deploy"}) {
		t.Errorf("clone stages = %v, want [fetch verify deploy]", got.Stages)
	}
}

func TestCloneEnvIsIndependent(t *testing.T) {
	base := template()
	base.Clone().Env("MODE", "dev").Env("EXTRA", "1")

	got := base.Build()
	if got.Env["MODE"] != "prod" {
		t.Errorf("template MODE = %q, want \"prod\": the clone shares the env map", got.Env["MODE"])
	}
	if _, ok := got.Env["EXTRA"]; ok {
		t.Error("template gained EXTRA from a clone")
	}
}

func TestSiblingClonesAreIndependent(t *testing.T) {
	base := template()
	a := base.Clone().Stage("a").Env("K", "a")
	b := base.Clone().Stage("b").Env("K", "b")

	if got := a.Build(); !slices.Equal(got.Stages, []string{"fetch", "verify", "a"}) || got.Env["K"] != "a" {
		t.Errorf("clone a = %+v, want stage \"a\" and K=a", got)
	}
	if got := b.Build(); !slices.Equal(got.Stages, []string{"fetch", "verify", "b"}) || got.Env["K"] != "b" {
		t.Errorf("clone b = %+v, want stage \"b\" and K=b", got)
	}
}

func TestCloneOfCloneIsIndependent(t *testing.T) {
	base := template()
	mid := base.Clone().Stage("mid")
	leaf := mid.Clone().Stage("leaf")

	if got := mid.Build(); !slices.Equal(got.Stages, []string{"fetch", "verify", "mid"}) {
		t.Errorf("mid stages = %v, want [fetch verify mid]", got.Stages)
	}
	if got := leaf.Build(); !slices.Equal(got.Stages, []string{"fetch", "verify", "mid", "leaf"}) {
		t.Errorf("leaf stages = %v, want [fetch verify mid leaf]", got.Stages)
	}
}

// TestConcurrentClonesAreIndependent is the graded test: the template is shared
// and read-only after start-up, and every worker extends its own clone. Run under
// -race (make test does).
func TestConcurrentClonesAreIndependent(t *testing.T) {
	const workers = 16

	base := template()

	var wg sync.WaitGroup
	errs := make(chan string, workers)

	for w := range workers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			tag := strconv.Itoa(id)

			got := base.Clone().Name("w"+tag).Stage("run-"+tag).Env("WORKER", tag).Build()

			want := []string{"fetch", "verify", "run-" + tag}
			if !slices.Equal(got.Stages, want) || got.Env["WORKER"] != tag || got.Env["MODE"] != "prod" {
				select {
				case errs <- "worker " + tag + " built " + got.Name + " with stages " + strconv.Itoa(len(got.Stages)) + " and WORKER=" + got.Env["WORKER"]:
				default:
				}
			}
		}(w)
	}

	wg.Wait()
	close(errs)
	if msg, ok := <-errs; ok {
		t.Fatalf("clones interfered: %s", msg)
	}

	if got := base.Build(); !slices.Equal(got.Stages, []string{"fetch", "verify"}) || len(got.Env) != 1 {
		t.Errorf("template after concurrent clones = %+v, want it untouched", got)
	}
}
