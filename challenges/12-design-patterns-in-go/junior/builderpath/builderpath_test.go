package builderpath

import "testing"

func TestEmptyBuildsRoot(t *testing.T) {
	if got := NewPath().Build(); got != "/" {
		t.Errorf("Build() = %q, want \"/\"", got)
	}
}

func TestSingleSegment(t *testing.T) {
	if got := NewPath().Add("api").Build(); got != "/api" {
		t.Errorf("Build() = %q, want \"/api\"", got)
	}
}

func TestChainedSegments(t *testing.T) {
	if got := NewPath().Add("api").Add("v1").Add("users").Build(); got != "/api/v1/users" {
		t.Errorf("Build() = %q, want \"/api/v1/users\"", got)
	}
}

func TestVariadicSegments(t *testing.T) {
	if got := NewPath().Add("api", "v1", "users").Build(); got != "/api/v1/users" {
		t.Errorf("Build() = %q, want \"/api/v1/users\"", got)
	}
}

func TestSurroundingSlashesTrimmed(t *testing.T) {
	if got := NewPath().Add("/api/", "//v1//").Build(); got != "/api/v1" {
		t.Errorf("Build() = %q, want \"/api/v1\"", got)
	}
}

func TestEmptySegmentsSkipped(t *testing.T) {
	if got := NewPath().Add("api", "", "v1").Add("").Build(); got != "/api/v1" {
		t.Errorf("Build() = %q, want \"/api/v1\"", got)
	}
}

func TestSlashOnlySegmentsSkipped(t *testing.T) {
	if got := NewPath().Add("/", "//").Build(); got != "/" {
		t.Errorf("Build() = %q, want \"/\"", got)
	}
}

func TestInnerSlashesKept(t *testing.T) {
	if got := NewPath().Add("api/v1", "users").Build(); got != "/api/v1/users" {
		t.Errorf("Build() = %q, want \"/api/v1/users\"", got)
	}
}

func TestBuildIsRepeatable(t *testing.T) {
	p := NewPath().Add("api", "v1")
	if a, b := p.Build(), p.Build(); a != b {
		t.Errorf("Build() twice = %q then %q, want the same path", a, b)
	}
}

func TestBuildersAreIndependent(t *testing.T) {
	a := NewPath().Add("a")
	b := NewPath().Add("b")
	if got := a.Build(); got != "/a" {
		t.Errorf("a.Build() = %q, want \"/a\"", got)
	}
	if got := b.Build(); got != "/b" {
		t.Errorf("b.Build() = %q, want \"/b\"", got)
	}
}
