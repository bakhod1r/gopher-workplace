package spamscorer

import (
	"reflect"
	"sync/atomic"
	"testing"
)

// model scores by message length and panics on an empty body, the way the
// upstream tokenizer does.
func model(calls *int64) func(string) int {
	return func(msg string) int {
		atomic.AddInt64(calls, 1)
		if msg == "" {
			panic("tokenizer: empty document")
		}
		return len(msg)
	}
}

func TestScoreMessages(t *testing.T) {
	cases := []struct {
		name     string
		messages []string
		want     []int
	}{
		{"all_scored", []string{"hello", "hi"}, []int{5, 2}},
		{"one_panics", []string{"hello", "", "hi"}, []int{5, -1, 2}},
		{"first_panics", []string{"", "ok"}, []int{-1, 2}},
		{"every_message_panics", []string{"", ""}, []int{-1, -1}},
		{"single_message", []string{"spam"}, []int{4}},
		{"no_messages", nil, []int{}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var calls int64
			got := ScoreMessages(tc.messages, model(&calls))
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ScoreMessages(%v) = %v, want %v", tc.messages, got, tc.want)
			}
			if calls != int64(len(tc.messages)) {
				t.Errorf("score called %d times, want %d", calls, len(tc.messages))
			}
		})
	}
}
