// Package syncbridge — Gopher Workplace challenge.
package syncbridge

// RelayReadings pushes raw sensor readings across the calibration bridge and
// returns the calibrated values in the original order. The bridge is a plain
// unbuffered channel: the producing side hands each reading to the consuming
// side, one at a time, with no queue in between.
//
// Examples:
//
//	readings 1,2,3 calibrate=+10 => [11 12 13]
//	readings 5     calibrate=+10 => [15]
//	readings (none)              => nil
func RelayReadings(readings []int, calibrate func(raw int) int) []int {
	bridge := make(chan int)

	// CHANGE CODE BELOW THIS LINE
	for _, raw := range readings {
		bridge <- calibrate(raw)
	}
	close(bridge)
	// CHANGE CODE ABOVE THIS LINE

	var calibrated []int
	for value := range bridge {
		calibrated = append(calibrated, value)
	}

	return calibrated
}
