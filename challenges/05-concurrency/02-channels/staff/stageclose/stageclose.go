// Package stageclose — Gopher Workplace challenge.
package stageclose

// Batch is a group of records handed to the next pipeline stage.
type Batch []int

// Batcher groups the incoming records into batches of size and forwards them
// downstream. The upstream closes when the file it is reading runs out, which
// almost never lands on a batch boundary: the final, partial batch is ordinary
// data and must be forwarded like any other before the stage closes.
//
// Examples:
//
//	Batcher(closed(1,2,3,4,5), 2)  => [1 2], [3 4], [5]
func Batcher(in <-chan int, size int) <-chan Batch {
	out := make(chan Batch)

	go func() {
		defer close(out)

		// CHANGE CODE BELOW THIS LINE
		batch := make(Batch, 0, size)
		for v := range in {
			batch = append(batch, v)
			if len(batch) == size {
				out <- batch
				batch = make(Batch, 0, size)
			}
		}
		// CHANGE CODE ABOVE THIS LINE
	}()

	return out
}
