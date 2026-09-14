// Package replicafirst — Gopher Workplace challenge.
package replicafirst

// FirstReplicaReply takes the first answer any read replica produces and
// reports it, ignoring the rest. It returns false only when every replica
// closes its channel without answering. It must not leak a goroutine or block
// on the replicas that never win.
//
// Examples:
//
//	replicas: [closed], [r2], [closed] => "r2", true
//	replicas: [closed], [closed]       => "",   false
//	replicas: (none)                   => "",   false
func FirstReplicaReply(replicas ...<-chan string) (string, bool) {
	// TODO(candidate): implement this.
	panic("not implemented")
}
