// Package quadraticappendbug — Gopher Workplace challenge.
package quadraticappendbug

// Recent returns the sample names most recent first: the input arrives oldest
// first, and the report shows the newest at the top. It must stay linear in
// the number of samples — profile captures routinely hold hundreds of
// thousands.
//
// Examples:
//
//	Recent(["a" "b" "c"]) => ["c" "b" "a"]
func Recent(names []string) []string {
	out := make([]string, 0, len(names))
	for _, n := range names {
		// CHANGE CODE BELOW THIS LINE
		out = append([]string{n}, out...)
		// CHANGE CODE ABOVE THIS LINE
	}
	return out
}
