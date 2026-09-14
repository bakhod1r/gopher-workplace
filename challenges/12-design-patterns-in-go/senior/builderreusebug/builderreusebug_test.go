package builderreusebug

import (
	"slices"
	"testing"
)

func TestBuild(t *testing.T) {
	got := NewBuilder().Title("daily").Column("id").Column("name").Filter("active").Limit(10).Build()
	if got.Title != "daily" || got.Limit != 10 {
		t.Errorf("Build() = %+v, want title \"daily\" and limit 10", got)
	}
	if !slices.Equal(got.Columns, []string{"id", "name"}) || !slices.Equal(got.Filters, []string{"active"}) {
		t.Errorf("Build() = %+v, want columns [id name] and filters [active]", got)
	}
}

func TestResetClearsEverything(t *testing.T) {
	b := NewBuilder().Title("daily").Column("id").Filter("active").Limit(10)
	_ = b.Build()

	got := b.Reset().Build()

	want := Report{}
	if got.Title != want.Title || got.Limit != want.Limit {
		t.Errorf("after Reset, Build() = %+v, want the zero Report", got)
	}
	if len(got.Columns) != 0 || len(got.Filters) != 0 {
		t.Errorf("after Reset, Build() = %+v, want no columns and no filters", got)
	}
}

func TestResetMatchesFreshBuilder(t *testing.T) {
	fresh := NewBuilder().Title("weekly").Build()

	used := NewBuilder().Title("daily").Column("id").Limit(99)
	_ = used.Build()
	reused := used.Reset().Title("weekly").Build()

	if reused.Limit != fresh.Limit {
		t.Errorf("reused Limit = %d, want %d: Reset must clear every field", reused.Limit, fresh.Limit)
	}
	if !slices.Equal(reused.Columns, fresh.Columns) {
		t.Errorf("reused Columns = %v, want %v", reused.Columns, fresh.Columns)
	}
	if reused.Title != fresh.Title {
		t.Errorf("reused Title = %q, want %q", reused.Title, fresh.Title)
	}
}

func TestSecondReportDoesNotInheritLimit(t *testing.T) {
	b := NewBuilder().Limit(500)
	_ = b.Build()

	if got := b.Reset().Title("t").Build(); got.Limit != 0 {
		t.Errorf("Limit = %d, want 0: the previous report's limit leaked", got.Limit)
	}
}

func TestBuildOwnsItsSlices(t *testing.T) {
	b := NewBuilder().Column("id")
	r := b.Build()
	b.Column("name")

	if !slices.Equal(r.Columns, []string{"id"}) {
		t.Errorf("Columns = %v, want [id]: the built report must not alias the builder", r.Columns)
	}
}

func TestResetIsChainable(t *testing.T) {
	if got := NewBuilder().Title("x").Reset().Title("y").Build(); got.Title != "y" {
		t.Errorf("Title = %q, want \"y\"", got.Title)
	}
}
