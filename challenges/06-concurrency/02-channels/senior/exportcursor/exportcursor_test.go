package exportcursor

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestExportPages(t *testing.T) {
	cases := []struct {
		name    string
		cursors []string
		workers int
		want    []string
	}{
		{"three_pages_two_workers", []string{"c1", "c2", "c3"}, 2, []string{"C1", "C2", "C3"}},
		{"single_page", []string{"c1"}, 4, []string{"C1"}},
		{"no_pages", nil, 2, nil},
		{"single_worker", []string{"a", "b", "c"}, 1, []string{"A", "B", "C"}},
		{"zero_workers_means_one", []string{"a", "b"}, 0, []string{"A", "B"}},
		{"more_pages_than_workers", []string{"a", "b", "c", "d", "e"}, 2, []string{"A", "B", "C", "D", "E"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ExportPages(tc.cursors, tc.workers, strings.ToUpper)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("ExportPages = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNoPageIsMissing(t *testing.T) {
	cursors := make([]string, 200)
	for i := range cursors {
		cursors[i] = "c" + strconv.Itoa(i)
	}

	got := ExportPages(cursors, 8, strings.ToUpper)
	if len(got) != 200 {
		t.Fatalf("len = %d, want 200", len(got))
	}
	for i, body := range got {
		if body == "" {
			t.Fatalf("page %d is missing from the export", i)
		}
		if want := strings.ToUpper(cursors[i]); body != want {
			t.Fatalf("page[%d] = %q, want %q", i, body, want)
		}
	}
}

func TestPagesAreInCursorOrder(t *testing.T) {
	got := ExportPages([]string{"zulu", "alpha", "mike"}, 3, strings.ToUpper)
	want := []string{"ZULU", "ALPHA", "MIKE"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ExportPages = %v, want %v", got, want)
	}
}

func TestFetchIsCalledForEveryCursor(t *testing.T) {
	calls := make(chan string, 16)
	got := ExportPages([]string{"a", "b", "c", "d"}, 2, func(c string) string {
		calls <- c
		return strings.ToUpper(c)
	})
	if !reflect.DeepEqual(got, []string{"A", "B", "C", "D"}) {
		t.Fatalf("ExportPages = %v, want [A B C D]", got)
	}
	if len(calls) != 4 {
		t.Errorf("fetch called %d times, want 4", len(calls))
	}
}
