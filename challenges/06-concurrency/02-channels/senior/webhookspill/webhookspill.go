// Package webhookspill — Gopher Workplace challenge.
package webhookspill

// Delivery is one queued webhook delivery attempt.
type Delivery struct {
	ID       string
	Endpoint string
}

// EnqueueDeliveries offers each delivery to the worker queue from inside the
// HTTP handler. The handler must answer the caller immediately, so a delivery
// that does not fit in the queue is spilled to the dead-letter list for the
// retry sweeper instead of waiting for a worker. Both lists keep input order.
//
// Examples:
//
//	queue cap 2, deliveries d1,d2,d3 => accepted [d1 d2], spilled [d3]
//	queue cap 5, deliveries d1       => accepted [d1],    spilled nil
//	queue cap 0, deliveries d1       => accepted nil,     spilled [d1]
func EnqueueDeliveries(queue chan Delivery, deliveries []Delivery) (accepted, spilled []string) {
	for _, delivery := range deliveries {
		select {
		case queue <- delivery:
			accepted = append(accepted, delivery.ID)
			// CHANGE CODE BELOW THIS LINE
			// CHANGE CODE ABOVE THIS LINE
		}
	}

	return accepted, spilled
}
