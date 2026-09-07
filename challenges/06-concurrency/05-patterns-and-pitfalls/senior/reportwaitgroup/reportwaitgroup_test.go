package reportwaitgroup

import (
	"reflect"
	"strconv"
	"testing"
)

func render(section string) string { return "html:" + section }

func TestBuildReport(t *testing.T) {
	cases := []struct {
		name     string
		sections []string
		want     []string
	}{
		{"two_sections", []string{"intro", "sales"}, []string{"html:intro", "html:sales"}},
		{"single_section", []string{"solo"}, []string{"html:solo"}},
		{"order_preserved", []string{"z", "a", "m"}, []string{"html:z", "html:a", "html:m"}},
		{"no_sections", nil, []string{}},
		{"repeated_names", []string{"a", "a"}, []string{"html:a", "html:a"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildReport(tc.sections, render)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("BuildReport(%v) = %v, want %v", tc.sections, got, tc.want)
			}
		})
	}
}

// TestBuildReportWaitsForEverySection is the load case: with hundreds of
// sections, a builder that hands the slice back before the renderers have
// finished returns blank slots — and races the caller against its own
// goroutines.
func TestBuildReportWaitsForEverySection(t *testing.T) {
	const n = 500

	sections := make([]string, n)
	want := make([]string, n)
	for i := range sections {
		sections[i] = "s" + strconv.Itoa(i)
		want[i] = render(sections[i])
	}

	got := BuildReport(sections, render)
	if len(got) != n {
		t.Fatalf("got %d sections, want %d", len(got), n)
	}

	missing := 0
	for i := range got {
		if got[i] == "" {
			missing++
		}
	}
	if missing > 0 {
		t.Fatalf("%d of %d sections were still rendering when BuildReport returned", missing, n)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("rendered sections do not match the input order")
	}
}
