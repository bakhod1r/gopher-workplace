// Package resetlenbug — Gopher Workplace challenge.
package resetlenbug

// AppendLine renders one log line into buf, reusing buf's existing capacity so
// the hot path allocates nothing. The buffer is reset before writing, so the
// returned bytes are exactly this line and nothing left over from the last
// one. The returned slice is the one to keep for the next call.
//
// Examples:
//
//	AppendLine(nil, "GET", 200) => "GET 200\n"
func AppendLine(buf []byte, method string, status int) []byte {
	// CHANGE CODE BELOW THIS LINE
	buf = buf[:len(buf)]
	// CHANGE CODE ABOVE THIS LINE
	buf = append(buf, method...)
	buf = append(buf, ' ')
	buf = appendInt(buf, status)
	buf = append(buf, '\n')
	return buf
}

func appendInt(b []byte, n int) []byte {
	if n == 0 {
		return append(b, '0')
	}
	if n < 0 {
		b = append(b, '-')
		n = -n
	}
	var tmp [20]byte
	i := len(tmp)
	for n > 0 {
		i--
		tmp[i] = byte('0' + n%10)
		n /= 10
	}
	return append(b, tmp[i:]...)
}
