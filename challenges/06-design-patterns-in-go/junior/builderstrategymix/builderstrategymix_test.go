package builderstrategymix

import (
	"slices"
	"testing"
)

func TestBareTable(t *testing.T) {
	if got := New("users").Build(); got != "SELECT * FROM users" {
		t.Errorf("Build = %q, want %q", got, "SELECT * FROM users")
	}
}

func TestOneCondition(t *testing.T) {
	got := New("users").Where("age > 18").Build()

	if want := "SELECT * FROM users WHERE age > 18"; got != want {
		t.Errorf("Build = %q, want %q", got, want)
	}
}

func TestConditionsAreJoinedInOrder(t *testing.T) {
	got := New("users").Where("age > 18").Where("active").Build()

	if want := "SELECT * FROM users WHERE age > 18 AND active"; got != want {
		t.Errorf("Build = %q, want %q", got, want)
	}
}

func TestLimit(t *testing.T) {
	got := New("users").Limit(10).Build()

	if want := "SELECT * FROM users LIMIT 10"; got != want {
		t.Errorf("Build = %q, want %q", got, want)
	}
}

func TestConditionsAndLimit(t *testing.T) {
	got := New("users").Where("age > 18").Where("active").Limit(10).Build()

	if want := "SELECT * FROM users WHERE age > 18 AND active LIMIT 10"; got != want {
		t.Errorf("Build = %q, want %q", got, want)
	}
}

func TestNonPositiveLimitIsOmitted(t *testing.T) {
	for _, n := range []int{0, -5} {
		if got := New("users").Limit(n).Build(); got != "SELECT * FROM users" {
			t.Errorf("Limit(%d) => %q, want no LIMIT clause", n, got)
		}
	}
}

func TestEmptyConditionIsIgnored(t *testing.T) {
	got := New("users").Where("").Where("active").Build()

	if want := "SELECT * FROM users WHERE active"; got != want {
		t.Errorf("Build = %q, want %q", got, want)
	}
}

func TestSettersReturnTheSameBuilder(t *testing.T) {
	b := New("users")

	if b.Where("a") != b || b.Limit(1) != b || b.Using(Debug) != b {
		t.Error("a setter returned a different builder; the chain is broken")
	}
}

func TestDebugStrategy(t *testing.T) {
	got := New("users").Where("a").Where("b").Limit(10).Using(Debug).Build()

	if want := "table=users where=2 limit=10"; got != want {
		t.Errorf("Build = %q, want %q", got, want)
	}
}

func TestDebugStrategyEmptyQuery(t *testing.T) {
	if got := New("users").Using(Debug).Build(); got != "table=users where=0 limit=0" {
		t.Errorf("Build = %q, want %q", got, "table=users where=0 limit=0")
	}
}

func TestStrategyCanBeSwappedAfterBuilding(t *testing.T) {
	b := New("users").Where("active")

	sql := b.Build()
	debug := b.Using(Debug).Build()

	if sql != "SELECT * FROM users WHERE active" {
		t.Errorf("SQL = %q", sql)
	}
	if debug != "table=users where=1 limit=0" {
		t.Errorf("Debug = %q", debug)
	}
}

func TestNilStrategyIsIgnored(t *testing.T) {
	got := New("users").Using(nil).Build()

	if got != "SELECT * FROM users" {
		t.Errorf("Build = %q, want the previous strategy to survive a nil", got)
	}
}

func TestCustomStrategy(t *testing.T) {
	count := FormatterFunc(func(q Query) string {
		if len(q.Where) == 0 {
			return "no conditions"
		}
		return "conditions"
	})

	if got := New("users").Using(count).Build(); got != "no conditions" {
		t.Errorf("Build = %q, want %q", got, "no conditions")
	}
	if got := New("users").Where("a").Using(count).Build(); got != "conditions" {
		t.Errorf("Build = %q, want %q", got, "conditions")
	}
}

func TestQueryIsACopy(t *testing.T) {
	b := New("users").Where("a")

	q := b.Query()
	q.Table = "other"
	q.Where = append(q.Where, "injected")

	if got := b.Build(); got != "SELECT * FROM users WHERE a" {
		t.Errorf("Build = %q: the builder was changed through the copy", got)
	}
}

func TestQueryContents(t *testing.T) {
	q := New("users").Where("a").Where("b").Limit(3).Query()

	if q.Table != "users" || q.Limit != 3 {
		t.Errorf("query = %+v", q)
	}
	if !slices.Equal(q.Where, []string{"a", "b"}) {
		t.Errorf("Where = %v, want [a b]", q.Where)
	}
}

func TestBuildIsRepeatable(t *testing.T) {
	b := New("users").Where("a")

	first, second := b.Build(), b.Build()
	if first != second {
		t.Errorf("second Build = %q, want %q", second, first)
	}
}
