package ingestpipeline

import (
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

func parse(line string) (Record, bool) {
	level, msg, ok := strings.Cut(line, " ")
	if !ok || level != "err" {
		return Record{}, false
	}
	return Record{Level: level, Message: msg}, true
}

func index(r Record) string { return "idx:" + r.Message }

// ingest runs IngestLines with a bound, so a pipeline that never terminates
// fails the test instead of hanging until the timeout kills the binary.
func ingest(t *testing.T, lines []string) []string {
	t.Helper()

	var got []string
	done := make(chan struct{})
	go func() {
		defer close(done)
		got = IngestLines(lines, parse, index)
	}()

	select {
	case <-done:
		return got
	case <-time.After(5 * time.Second):
		t.Fatal("IngestLines did not return within 5s: the consumer is still ranging a channel that nobody closes")
		return nil
	}
}

func TestIngestLines(t *testing.T) {
	cases := []struct {
		name  string
		lines []string
		want  []string
	}{
		{"one_error_line", []string{"err disk", "info ok"}, []string{"idx:disk"}},
		{"all_errors", []string{"err a", "err b"}, []string{"idx:a", "idx:b"}},
		{"nothing_matches", []string{"info ok", "warn hot"}, []string{}},
		{"malformed_line_skipped", []string{"garbage", "err a"}, []string{"idx:a"}},
		{"empty_input", nil, []string{}},
		{"order_preserved", []string{"err z", "err a", "err m"}, []string{"idx:z", "idx:a", "idx:m"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ingest(t, tc.lines)
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("IngestLines(%v) = %v, want %v", tc.lines, got, tc.want)
			}
		})
	}
}

func TestIngestLinesHandlesLargeStream(t *testing.T) {
	const n = 2000

	lines := make([]string, n)
	var want []string
	for i := range lines {
		if i%2 == 0 {
			lines[i] = "info skip" + strconv.Itoa(i)
			continue
		}
		lines[i] = "err e" + strconv.Itoa(i)
		want = append(want, "idx:e"+strconv.Itoa(i))
	}

	got := ingest(t, lines)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("IngestLines() returned %d IDs, want %d", len(got), len(want))
	}
}
