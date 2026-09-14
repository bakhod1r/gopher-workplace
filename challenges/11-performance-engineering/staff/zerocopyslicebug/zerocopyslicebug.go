// Package zerocopyslicebug — Gopher Workplace challenge.
package zerocopyslicebug

// Chunk hands out views into a frame buffer without copying it: every returned
// chunk aliases the parent's bytes. Callers are allowed to append to a chunk
// they were given — appending must not be able to reach into the next chunk.
//
// Examples:
//
//	Chunk([]byte("abcdef"), 2) => ["ab", "cd", "ef"]
//	Chunk([]byte("abcde"), 2)  => ["ab", "cd", "e"]
//	Chunk(nil, 4)              => []
func Chunk(buf []byte, size int) [][]byte {
	if size < 1 || len(buf) == 0 {
		return nil
	}
	out := make([][]byte, 0, (len(buf)+size-1)/size)
	for i := 0; i < len(buf); i += size {
		end := min(i+size, len(buf))
		// CHANGE CODE BELOW THIS LINE
		out = append(out, buf[i:end])
		// CHANGE CODE ABOVE THIS LINE
	}
	return out
}

// Frame is a decoded record: a header chunk and a payload chunk, both views
// into the same frame buffer.
type Frame struct {
	Header  []byte
	Payload []byte
}

// Split cuts a frame buffer into a fixed-size header and the payload that
// follows it. Both are views into buf, and appending to either must not
// disturb the other.
//
// Examples:
//
//	Split([]byte("HDRbody"), 3) => Frame{Header: "HDR", Payload: "body"}
func Split(buf []byte, headerLen int) Frame {
	if headerLen > len(buf) {
		headerLen = len(buf)
	}
	chunks := Chunk(buf, headerLen)
	if len(chunks) == 0 {
		return Frame{}
	}
	f := Frame{Header: chunks[0]}
	for _, c := range chunks[1:] {
		f.Payload = append(f.Payload, c...)
	}
	return f
}

// Spare reports how many bytes a chunk can take by appending before it must
// allocate a buffer of its own. A view that is safe to append to has no spare
// room at all.
//
// Examples:
//
//	Spare(Chunk([]byte("abcdef"), 2)[0]) => 0
func Spare(chunk []byte) int { return cap(chunk) - len(chunk) }
