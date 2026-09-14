// Package featurematrix — Gopher Workplace challenge.
package featurematrix

import (
	"sort"
	"sync"
)

// Matrix records feature-flag exposures. Every request reads which flags are
// on — constantly — while exposure counts are recorded alongside. The
// read-heavy shape is why this is an RWMutex rather than a plain Mutex.
type Matrix struct {
	mu        sync.RWMutex
	enabled   map[string]bool
	exposures map[string]int
}

// NewMatrix returns a matrix with the given flags enabled.
func NewMatrix(enabled []string) *Matrix {
	m := &Matrix{enabled: map[string]bool{}, exposures: map[string]int{}}
	for _, f := range enabled {
		m.enabled[f] = true
	}
	return m
}

// Enabled reports whether a flag is on.
//
// Examples:
//
//	NewMatrix([]string{"new-ui"}).Enabled("new-ui")  => true
func (m *Matrix) Enabled(flag string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.enabled[flag]
}

// Exposures returns how many times a flag was recorded as shown.
func (m *Matrix) Exposures(flag string) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.exposures[flag]
}

// Flags returns every flag with a recorded exposure, sorted.
func (m *Matrix) Flags() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]string, 0, len(m.exposures))
	for f := range m.exposures {
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

// Record counts one exposure of a flag. It is called from every request
// goroutine that renders a flagged experience.
//
// Examples:
//
//	m.Record("new-ui"); m.Exposures("new-ui")  => 1
func (m *Matrix) Record(flag string) {
	// CHANGE CODE BELOW THIS LINE
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.exposures[flag]++
	// CHANGE CODE ABOVE THIS LINE
}
