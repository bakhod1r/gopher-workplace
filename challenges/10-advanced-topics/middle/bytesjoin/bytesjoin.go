// Package bytesjoin — Gopher Workplace challenge.
package bytesjoin

// Join concatenates parts with sep between them.
//
// The exact output length is known before any byte is written, so the result
// is allocated once and never grown.
//
// Examples:
//
//	Join([][]byte{[]byte("a"), []byte("b")}, ',') => []byte("a,b")
func Join(parts [][]byte, sep byte) []byte {
	panic("not implemented")
}
