package percentiletiebreakbug

import (
	"strconv"
	"testing"
	"time"
)

func rotate(rows []Row, k int) []Row {
	out := make([]Row, 0, len(rows))
	out = append(out, rows[k:]...)
	out = append(out, rows[:k]...)
	return out
}

func TestPercentileRowOnDistinctValues(t *testing.T) {
	rows := []Row{{"b", 2}, {"a", 1}, {"c", 3}}
	got, ok := PercentileRow(rows, 0)
	if !ok || got != (Row{"a", 1}) {
		t.Errorf("PercentileRow(p=0) = %v, %v, want {a 1}, true", got, ok)
	}
	if got, _ := PercentileRow(rows, 100); got != (Row{"c", 3}) {
		t.Errorf("PercentileRow(p=100) = %v, want {c 3}", got)
	}
}

func TestPercentileRowEmpty(t *testing.T) {
	if _, ok := PercentileRow(nil, 50); ok {
		t.Error("PercentileRow(nil) reported a row")
	}
}

func TestPercentileRowBreaksTiesByName(t *testing.T) {
	// Six rows share the value 5; the row at p=50 of the nine must be the
	// smallest name among the tied block, whatever order the rows arrive in.
	rows := []Row{
		{"z", 5}, {"m", 5}, {"d", 5}, {"q", 5}, {"g", 5}, {"t", 5},
		{"a", 1}, {"b", 2}, {"c", 9},
	}
	want := Row{"m", 5}
	for k := range rows {
		got, _ := PercentileRow(rotate(rows, k), 50)
		if got != want {
			t.Fatalf("rotation %d: PercentileRow(p=50) = %v, want %v — ties must be broken by name", k, got, want)
		}
	}
}

func TestPercentileRowIsOrderIndependent(t *testing.T) {
	rows := []Row{
		{"e", 4}, {"a", 4}, {"h", 4}, {"c", 4}, {"f", 4},
		{"b", 4}, {"g", 4}, {"d", 4}, {"i", 1}, {"j", 9},
	}
	want, _ := PercentileRow(rows, 90)
	for k := range rows {
		got, _ := PercentileRow(rotate(rows, k), 90)
		if got != want {
			t.Fatalf("rotation %d: PercentileRow(p=90) = %v, want %v — the answer must not depend on input order", k, got, want)
		}
	}
}

func TestPercentileRowDoesNotReorderInput(t *testing.T) {
	rows := []Row{{"c", 3}, {"a", 1}, {"b", 2}}
	before := append([]Row(nil), rows...)
	PercentileRow(rows, 50)
	for i := range rows {
		if rows[i] != before[i] {
			t.Fatalf("input reordered: %v, want %v", rows, before)
		}
	}
}

func TestPercentileRowScales(t *testing.T) {
	const n = 500000
	rows := make([]Row, n)
	for i := range rows {
		rows[i] = Row{Name: "sym" + strconv.Itoa(i), Value: float64(i % 1000)}
	}
	done := make(chan Row, 1)
	go func() {
		r, _ := PercentileRow(rows, 99)
		done <- r
	}()
	select {
	case got := <-done:
		if got.Value != 989 {
			t.Errorf("p99 value = %v, want 989", got.Value)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("PercentileRow did not finish %d rows in 3s — ordering must stay n log n", n)
	}
}

func TestPercentileRowAllocatesOnce(t *testing.T) {
	rows := make([]Row, 1000)
	for i := range rows {
		rows[i] = Row{Name: "sym" + strconv.Itoa(i), Value: float64(i % 17)}
	}
	if got := testing.AllocsPerRun(10, func() { PercentileRow(rows, 50) }); got > 2 {
		t.Errorf("AllocsPerRun = %v, want at most 2 — one working copy per query", got)
	}
}
