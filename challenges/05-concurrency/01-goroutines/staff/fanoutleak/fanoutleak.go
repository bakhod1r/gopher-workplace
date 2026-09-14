// Package fanoutleak — Gopher Workplace challenge.
package fanoutleak

// scanResult is one repository's answer.
type scanResult struct {
	findings int
	err      error
}

// ScanRepos scans every repository on its own goroutine and returns the total
// number of findings. The first scanner that fails ends the run: the caller
// gets that error, and no goroutine is left behind.
//
// Examples:
//
//	ScanRepos([]string{"a", "b"}, ok)   => 2, nil
//	ScanRepos([]string{"bad"}, failing) => 0, errScan
//	ScanRepos(nil, ok)                  => 0, nil
func ScanRepos(repos []string, scan func(string) (int, error)) (int, error) {
	if len(repos) == 0 {
		return 0, nil
	}

	// CHANGE CODE BELOW THIS LINE
	results := make(chan scanResult)
	// CHANGE CODE ABOVE THIS LINE

	for _, repo := range repos {
		go func(repo string) {
			findings, err := scan(repo)
			results <- scanResult{findings: findings, err: err}
		}(repo)
	}

	total := 0
	for range repos {
		result := <-results
		if result.err != nil {
			return 0, result.err
		}
		total += result.findings
	}

	return total, nil
}
