// Package replicasync — Gopher Workplace challenge.
package replicasync

import "sync"

// ReplicateRecord writes one record to every replica in parallel and returns
// the acknowledgements, sorted by replica index so the write quorum can be
// audited. Every replica reports on the same unbuffered ack channel.
//
// Examples:
//
//	replicas r1,r2 write=upper => [R1 R2]
//	replicas r1    write=upper => [R1]
//	replicas (none)            => nil
func ReplicateRecord(replicas []string, write func(replica string) string) []string {
	if len(replicas) == 0 {
		return nil
	}

	type ack struct {
		index int
		reply string
	}

	acks := make(chan ack)

	var wg sync.WaitGroup
	for i, replica := range replicas {
		wg.Add(1)
		go func(i int, replica string) {
			defer wg.Done()
			acks <- ack{index: i, reply: write(replica)}
		}(i, replica)
	}

	// CHANGE CODE BELOW THIS LINE
	wg.Wait()
	close(acks)
	// CHANGE CODE ABOVE THIS LINE

	replies := make([]string, len(replicas))
	for a := range acks {
		replies[a.index] = a.reply
	}

	return replies
}
