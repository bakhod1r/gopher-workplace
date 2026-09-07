// Package searchhedge — Gopher Workplace challenge.
package searchhedge

// SearchShards queries every search shard in parallel, keeps the first want
// hits to come back, and cancels the shards that are still running by closing
// the done channel handed to each query. A shard that is cancelled must be
// able to finish and release its connection.
//
// Examples:
//
//	shards a,b,c want 1 => the first hit; b and c cancelled
//	shards a     want 5 => the single hit
//	shards (none) want 2 => nil
func SearchShards(shards []string, want int, query func(shard string, done <-chan struct{}) string) []string {
	if len(shards) == 0 || want < 1 {
		return nil
	}

	hits := make(chan string)
	done := make(chan struct{})

	for _, shard := range shards {
		go func(shard string) {
			hit := query(shard, done)
			select {
			case hits <- hit:
			case <-done:
			}
		}(shard)
	}

	var found []string
	for i := 0; i < want && i < len(shards); i++ {
		found = append(found, <-hits)
	}

	// CHANGE CODE BELOW THIS LINE
	// CHANGE CODE ABOVE THIS LINE

	return found
}
