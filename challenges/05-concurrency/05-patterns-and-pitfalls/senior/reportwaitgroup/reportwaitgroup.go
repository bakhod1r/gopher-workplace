// Package reportwaitgroup — Gopher Workplace challenge.
package reportwaitgroup

import "sync"

// BuildReport renders every section of a report concurrently and returns the
// rendered sections in report order. Each section owns its own slot, so the
// renderers need no lock — but the caller may only read the slice once every
// renderer has finished writing to it.
//
// Examples:
//
//	BuildReport(["intro" "sales"], render) => ["html:intro" "html:sales"]
//	BuildReport(["solo"], render)          => ["html:solo"]
//	BuildReport(nil, render)               => []
func BuildReport(sections []string, render func(string) string) []string {
	if len(sections) == 0 {
		return []string{}
	}

	out := make([]string, len(sections))

	var wg sync.WaitGroup
	// CHANGE CODE BELOW THIS LINE
	for i, section := range sections {
		wg.Add(1)
		go func(i int, section string) {
			defer wg.Done()
			out[i] = render(section)
		}(i, section)
	}
	// CHANGE CODE ABOVE THIS LINE

	return out
}
