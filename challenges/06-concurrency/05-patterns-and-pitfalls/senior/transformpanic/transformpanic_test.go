package transformpanic

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// up upper-cases a record and panics on anything starting with "boom".
func up(record string) string {
	if strings.HasPrefix(record, "boom") {
		panic("transform exploded on " + record)
	}
	return strings.ToUpper(record)
}

func ok(record string) Outcome {
	return Outcome{Record: record, Out: strings.ToUpper(record)}
}

func TestTransformAll(t *testing.T) {
	cases := []struct {
		name    string
		records []string
		workers int
		want    []Outcome
	}{
		{"all_good", []string{"a", "b"}, 2, []Outcome{ok("a"), ok("b")}},
		{"order_preserved", []string{"z", "a", "m"}, 3, []Outcome{ok("z"), ok("a"), ok("m")}},
		{"single_worker", []string{"p", "q"}, 1, []Outcome{ok("p"), ok("q")}},
		{"no_records", nil, 2, []Outcome{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := TransformAll(tc.records, tc.workers, up)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("TransformAll() = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// TestTransformAllReportsPanics is the contract that matters: a panicking
// transform becomes that record's error, and its neighbours are unaffected.
func TestTransformAllReportsPanics(t *testing.T) {
	records := []string{"a", "boom-1", "c"}

	got := TransformAll(records, 3, up)
	if len(got) != len(records) {
		t.Fatalf("got %d outcomes, want %d", len(got), len(records))
	}

	if !reflect.DeepEqual(got[0], ok("a")) || !reflect.DeepEqual(got[2], ok("c")) {
		t.Fatalf("neighbouring records were affected: %+v", got)
	}

	bad := got[1]
	if bad.Record != "boom-1" {
		t.Errorf("outcome[1].Record = %q, want %q — the record itself was lost", bad.Record, "boom-1")
	}
	if bad.Err == nil {
		t.Fatalf("outcome[1].Err = nil, want an error — the panic was swallowed")
	}
	if !strings.Contains(bad.Err.Error(), "panicked") {
		t.Errorf("outcome[1].Err = %q, want it to mention that the transform panicked", bad.Err)
	}
	if bad.Out != "" {
		t.Errorf("outcome[1].Out = %q, want empty", bad.Out)
	}
}

func TestTransformAllSurvivesManyPanics(t *testing.T) {
	const n = 300

	records := make([]string, n)
	panics := 0
	for i := range records {
		if i%4 == 0 {
			records[i] = "boom-" + strconv.Itoa(i)
			panics++
			continue
		}
		records[i] = "r" + strconv.Itoa(i)
	}

	got := TransformAll(records, 6, up)
	failed := 0
	for i, o := range got {
		if o.Record != records[i] {
			t.Fatalf("outcome[%d].Record = %q, want %q", i, o.Record, records[i])
		}
		if o.Err != nil {
			failed++
		}
	}
	if failed != panics {
		t.Errorf("%d outcomes carry an error, want %d", failed, panics)
	}
}
