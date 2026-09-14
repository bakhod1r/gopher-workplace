// Package mapdelete — Gopher Workplace challenge.
package mapdelete

// DeleteKeys deletes every key in keys from m, then reports len(m), whether any
// of those keys still reads back with ok == true, and the sum of the values
// read back for them.
//
// Deleting a key that is not in the map is a no-op, and a deleted key reads
// back as the zero value with ok == false, so sum is always 0.
//
// Examples:
//
//	m = {"a":1,"b":2}, keys = ["a"]     => 1, false, 0
//	m = {"a":1,"b":2}, keys = ["z"]     => 2, false, 0
//	m = {"a":1}, keys = ["a","a"]       => 0, false, 0
func DeleteKeys(m map[string]int, keys []string) (size int, anyPresent bool, sum int) {
	panic("not implemented")
}
