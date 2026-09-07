// Package bitrateprobe — Gopher Workplace challenge.
package bitrateprobe

// BestVariant measures every encoding variant concurrently and returns the name
// of the one with the highest measured bitrate. Ties are broken by the
// lexicographically smallest name so the player always pins the same variant
// for the same manifest. An empty variant list returns "".
//
// Examples:
//
//	BestVariant([]string{"720p", "1080p"}, measure)  => "1080p"
//	BestVariant([]string{"a", "b"}, measure)         => "a"   // equal bitrates
//	BestVariant(nil, measure)                        => ""
func BestVariant(variants []string, measure func(variant string) int) string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
