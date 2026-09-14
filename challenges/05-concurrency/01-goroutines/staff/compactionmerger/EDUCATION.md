# Compaction Merger

## Intuition

The mutex in the buggy version guards the wrong instruction. `cursor++` is atomic with respect to other workers — the counter itself is never corrupted, which is why the final record count is exactly right. But the value each worker *uses* was read before the lock was taken, so two workers can both read 41, both then increment (to 42 and 43), and both write their record into `out[41]`. One record is overwritten, `out[42]` is never written, and the block has a hole where a row used to be.

That is the whole lesson: a claim is a read-modify-write. Reading the number and advancing it are one operation, and any gap between them is a slot handed out twice.

The failure mode is the nastiest kind — silent, correct-looking, and only visible if you compare the output *set* against the input set.

## Approach

1. Take the lock.
2. Read the cursor into `slot` and advance it, both inside the critical section.
3. Release, then write the record into the slot this worker now owns exclusively.
4. Keep the write outside the lock: distinct slots are distinct memory, and holding the lock across the write would serialise the merge for nothing.

## Solution

```go
// Package compactionmerger — Gopher Workplace challenge.
package compactionmerger

import "sync"

// MergeSegments compacts a set of on-disk segments into one output block.
// Workers merge their own segment concurrently and claim a slot in the output
// for every record they emit. Every record must land in a slot of its own —
// the output block is the new source of truth, and an overwritten slot is a
// record that no longer exists.
//
// It returns the output block and the number of records written.
//
// Examples:
//
//	MergeSegments([][]string{{"a"}, {"b"}}, 2) => 2 records
//	MergeSegments(nil, 4)                      => [], 0
//	MergeSegments(segments, 0)                 => [], 0
func MergeSegments(segments [][]string, workers int) ([]string, int) {
	if len(segments) == 0 || workers <= 0 {
		return nil, 0
	}

	total := 0
	for _, segment := range segments {
		total += len(segment)
	}

	out := make([]string, total)
	cursor := 0
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, segment := range segments {
		wg.Add(1)
		go func(segment []string) {
			defer wg.Done()
			for _, record := range segment {
				mu.Lock()
				slot := cursor
				cursor++
				mu.Unlock()
				out[slot] = record
			}
		}(segment)
	}

	wg.Wait()
	return out, total
}
```

## Walkthrough

- `single_segment` merges 500 records correctly with the bug in place: one worker means no window between the read and the increment.
- `TestMergeSegmentsUnderLoad` merges 80,000 records from 16 segments. The count comes back right — it always does — while the set comparison fails and the failure message counts the empty slots left behind by the double-claims.
- Under `-race` the detector reports two workers writing the same `out[slot]`, which is the direct evidence that the slot was handed out twice.
- After the fix each worker leaves the critical section holding a slot number nobody else can hold, and the record write happens outside the lock, so the merge stays parallel.

## Pitfalls

- Holding the mutex across the record write as well. Correct, and it makes the compaction fully serial — the copy is the expensive part.
- Replacing the mutex with `atomic.AddInt64(&cursor, 1)` and using the *returned* value minus one. That is the better fix here: one instruction, no lock, same guarantee. Using `Load` and then `Add` reintroduces the same bug in atomic clothing.
- Giving each worker a precomputed range of slots (`base` per segment). Faster still, since there is no shared cursor at all — but it changes the output ordering guarantees, so decide whether the block must be in segment order.
- Trusting the record count as a correctness signal. It is computed from the input and never noticed the loss.
- Assuming empty slots would be obvious downstream. A zero-valued record in a compacted block reads as a legitimately empty field.
