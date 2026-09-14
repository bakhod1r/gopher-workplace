// Package certrenewal — Gopher Workplace challenge.
package certrenewal

// RenewCerts renews the TLS certificate of every domain concurrently. It
// returns the remaining validity in days per domain, in input order, using -1
// for a domain whose renewal failed, plus the failed domain names sorted for
// the alert that goes out afterwards.
//
// Examples:
//
//	RenewCerts([]string{"a.com"}, renew)            => [90], []
//	RenewCerts([]string{"a.com", "b.com"}, renew)   => [90 -1], ["b.com"]
//	RenewCerts(nil, renew)                          => [], []
func RenewCerts(domains []string, renew func(domain string) (int, error)) ([]int, []string) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
