// Package eventbroadcast — Gopher Workplace challenge.
package eventbroadcast

// Broadcast delivers every room event to every subscriber inbox, in order, and
// closes each inbox once the room feed has been fully delivered so that each
// subscriber's range loop terminates.
//
// Examples:
//
//	events e1,e2 to 2 inboxes => both inboxes: e1 e2, then closed
//	events e1    to 1 inbox   => inbox: e1, then closed
//	events (none) to 2 inboxes => both inboxes closed, empty
func Broadcast(events []string, inboxes []chan string) {
	for _, event := range events {
		for _, inbox := range inboxes {
			inbox <- event
			// CHANGE CODE BELOW THIS LINE
			close(inbox)
			// CHANGE CODE ABOVE THIS LINE
		}
	}

	for _, inbox := range inboxes {
		close(inbox)
	}
}
