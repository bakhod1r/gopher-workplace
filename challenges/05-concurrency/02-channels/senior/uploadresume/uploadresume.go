// Package uploadresume — Gopher Workplace challenge.
package uploadresume

// ResumeFrom reads the uploader's progress stream to find out which parts are
// already stored, stopping once it sees the checkpoint part. The stream is
// owned by the uploader, which produces the part IDs and closes the channel
// when the upload ends; the resumer only reads.
//
// Examples:
//
//	progress p1,p2,p3 upTo p2 => [p1 p2]
//	progress p1,p2    upTo p9 => [p1 p2]
//	progress (closed)         => nil
func ResumeFrom(progress chan string, upTo string) []string {
	var stored []string

	for part := range progress {
		stored = append(stored, part)
		if part == upTo {
			// CHANGE CODE BELOW THIS LINE
			close(progress)
			// CHANGE CODE ABOVE THIS LINE
			break
		}
	}

	return stored
}
