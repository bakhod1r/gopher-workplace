// Package spamscorer — Gopher Workplace challenge.
package spamscorer

// ScoreMessages scores every queued message in its own goroutine and returns
// the scores in input order. The scoring model is third-party code that panics
// on some inputs; a panic must be contained inside the goroutine that hit it
// and reported as a score of -1, because one poisonous message may not take the
// whole mail filter — and the process — down.
//
// Examples:
//
//	ScoreMessages([]string{"hello"}, score)     => [5]
//	ScoreMessages([]string{""}, score)          => [-1]
//	ScoreMessages(nil, score)                   => []
func ScoreMessages(messages []string, score func(message string) int) []int {
	// TODO(candidate): implement this.
	panic("not implemented")
}
