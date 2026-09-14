// Package snapshotreader — Gopher Workplace challenge.
package snapshotreader

// ReadSnapshot merges the rows of a table snapshot: the live reader streams
// rows still in the write-ahead log, the archive reader streams rows already
// compacted to cold storage. Both readers are drained completely; rows may be
// interleaved in any order.
//
// Examples:
//
//	live l1,l2 archive a1 => three rows
//	live (closed) archive a1,a2 => two rows
//	live (closed) archive (closed) => nil
func ReadSnapshot(live, archive <-chan string) []string {
	var rows []string

	for live != nil || archive != nil {
		select {
		case row, ok := <-live:
			if !ok {
				live = nil
				continue
			}
			rows = append(rows, row)
			// CHANGE CODE BELOW THIS LINE
			live = nil
			// CHANGE CODE ABOVE THIS LINE
		case row, ok := <-archive:
			if !ok {
				archive = nil
				continue
			}
			rows = append(rows, row)
		}
	}

	return rows
}
