// Package auditbuilder — Gopher Workplace challenge.
package auditbuilder

import (
	"strings"
	"sync"
)

// BuildAuditLog renders one audit line per event and returns the whole log as a
// single string plus its length in bytes. The renderers run concurrently
// because the batch is large, but the log they produce must contain every line
// exactly once and nothing else.
//
// Examples:
//
//	BuildAuditLog([]string{"a"}, 1)      => "a\n", 2
//	BuildAuditLog(nil, 4)                => "", 0
//	BuildAuditLog([]string{"a"}, 0)      => "", 0
func BuildAuditLog(events []string, workers int) (string, int) {
	if len(events) == 0 || workers <= 0 {
		return "", 0
	}

	var log strings.Builder
	var wg sync.WaitGroup

	chunk := (len(events) + workers - 1) / workers
	for start := 0; start < len(events); start += chunk {
		end := start + chunk
		if end > len(events) {
			end = len(events)
		}

		wg.Add(1)
		go func(part []string) {
			defer wg.Done()
			for _, event := range part {
				// CHANGE CODE BELOW THIS LINE
				log.WriteString(event)
				log.WriteByte('\n')
				// CHANGE CODE ABOVE THIS LINE
			}
		}(events[start:end])
	}

	wg.Wait()
	return log.String(), log.Len()
}
