// Package histbucketedgebug — Gopher Workplace challenge.
package histbucketedgebug

// Bucketize counts how many values fall in each bucket. bounds holds the
// inclusive upper edge of each bucket in increasing order; a value equal to an
// edge belongs to that bucket, not the next one. Values above the last edge go
// in a final overflow bucket, so the result is len(bounds)+1 counts.
//
// Examples:
//
//	Bucketize([1 10 11], [10]) => [2 1]
func Bucketize(values []int64, bounds []int64) []int {
	counts := make([]int, len(bounds)+1)
	for _, v := range values {
		idx := len(bounds)
		for i, b := range bounds {
			// CHANGE CODE BELOW THIS LINE
			if v < b {
				// CHANGE CODE ABOVE THIS LINE
				idx = i
				break
			}
		}
		counts[idx]++
	}
	return counts
}
