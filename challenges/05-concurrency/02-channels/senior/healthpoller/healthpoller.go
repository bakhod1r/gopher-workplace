// Package healthpoller — Gopher Workplace challenge.
package healthpoller

// PollHealth takes one snapshot of the fleet: for every probe it reports the
// status waiting on that probe's channel right now, or "unknown" when the
// probe has not published anything yet. The poller runs on the request path,
// so it must never wait for a probe to produce.
//
// Examples:
//
//	probes web=[ok] db=[]      => {web:ok db:unknown}
//	probes web=[degraded]      => {web:degraded}
//	probes (none)              => {}
func PollHealth(probes map[string]chan string) map[string]string {
	statuses := make(map[string]string, len(probes))

	for name, probe := range probes {
		select {
		case status := <-probe:
			statuses[name] = status
			// CHANGE CODE BELOW THIS LINE
			// CHANGE CODE ABOVE THIS LINE
		}
	}

	return statuses
}
