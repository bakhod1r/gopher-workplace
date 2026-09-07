// Package bulkupload — Gopher Workplace challenge.
package bulkupload

// UploadParts uploads every part of a multipart object, keeping at most
// inFlight uploads open against the object store at any moment, and returns
// the parts that failed in the original part order. An inFlight of zero or
// less means one upload at a time. The result is nil when everything landed.
//
// Examples:
//
//	parts p1,p2,p3 inFlight 2, p2 fails => [p2]
//	parts p1       inFlight 9, all ok   => nil
//	parts (none)   inFlight 4           => nil
func UploadParts(parts []string, inFlight int, upload func(part string) bool) []string {
	// TODO(candidate): implement this.
	panic("not implemented")
}
