package builderquery

import "testing"

func TestBuildMinimal(t *testing.T) {
	if got := NewQuery().From("users").Build(); got != "SELECT * FROM users" {
		t.Errorf("Build() = %q, want \"SELECT * FROM users\"", got)
	}
}

func TestBuildColumns(t *testing.T) {
	got := NewQuery().Select("id", "name").From("users").Build()
	if got != "SELECT id, name FROM users" {
		t.Errorf("Build() = %q, want \"SELECT id, name FROM users\"", got)
	}
}

func TestSelectAppends(t *testing.T) {
	got := NewQuery().Select("id").Select("name", "email").From("users").Build()
	if got != "SELECT id, name, email FROM users" {
		t.Errorf("Build() = %q, want \"SELECT id, name, email FROM users\"", got)
	}
}

func TestWhereJoinsWithAnd(t *testing.T) {
	got := NewQuery().From("users").Where("age > 18").Where("active").Build()
	if got != "SELECT * FROM users WHERE age > 18 AND active" {
		t.Errorf("Build() = %q, want \"SELECT * FROM users WHERE age > 18 AND active\"", got)
	}
}

func TestLimit(t *testing.T) {
	got := NewQuery().From("users").Where("active").Limit(10).Build()
	if got != "SELECT * FROM users WHERE active LIMIT 10" {
		t.Errorf("Build() = %q, want \"SELECT * FROM users WHERE active LIMIT 10\"", got)
	}
}

func TestLimitZeroIsNoLimit(t *testing.T) {
	if got := NewQuery().From("users").Limit(0).Build(); got != "SELECT * FROM users" {
		t.Errorf("Build() = %q, want no LIMIT clause", got)
	}
	if got := NewQuery().From("users").Limit(-1).Build(); got != "SELECT * FROM users" {
		t.Errorf("Build() = %q, want no LIMIT clause", got)
	}
}

func TestLastFromWins(t *testing.T) {
	if got := NewQuery().From("a").From("b").Build(); got != "SELECT * FROM b" {
		t.Errorf("Build() = %q, want \"SELECT * FROM b\"", got)
	}
}

func TestNoTableBuildsEmpty(t *testing.T) {
	if got := NewQuery().Select("id").Where("active").Build(); got != "" {
		t.Errorf("Build() = %q, want \"\" when no table is set", got)
	}
}

func TestChainOrderDoesNotMatter(t *testing.T) {
	a := NewQuery().From("users").Select("id").Limit(5).Where("active").Build()
	b := NewQuery().Select("id").Where("active").From("users").Limit(5).Build()
	if a != b {
		t.Errorf("clause order changed the result: %q vs %q", a, b)
	}
}

func TestBuildIsRepeatable(t *testing.T) {
	q := NewQuery().From("users").Where("active")
	first := q.Build()
	second := q.Build()
	if first != second {
		t.Errorf("Build() twice = %q then %q, want the same statement", first, second)
	}
}
