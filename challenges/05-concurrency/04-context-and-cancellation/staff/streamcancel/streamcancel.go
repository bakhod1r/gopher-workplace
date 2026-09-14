// Package streamcancel — Gopher Workplace challenge.
package streamcancel

import "context"

// Publish streams rows to the subscriber's channel until the rows run out or
// the subscriber goes away.
//
// The subscriber is a browser on the other end of a websocket: it disconnects
// constantly, and when it does the row query behind this stream must stop.
// Result sets run to millions of rows, so a publisher that keeps going after the
// subscriber has left holds a database cursor open for the whole scan.
//
// It reports how many rows it published.
//
// Examples:
//
//	subscriber disconnects after 10 rows  => Publish returns promptly
func Publish(ctx context.Context, rows []int, out chan<- int) int {
	published := 0

	for _, row := range rows {
		// CHANGE CODE BELOW THIS LINE
		out <- row
		// CHANGE CODE ABOVE THIS LINE

		published++
	}

	return published
}
