package piscine

// CollatzCountdown returns the number of steps required to reach 1
// using the Collatz conjecture (3n+1 / n/2). Returns -1 for non-positive input.
func CollatzCountdown(start int) int {
	if start <= 0 {
		return -1
	}
	m := start
	count := 0
	for {
		if m%2 == 0 {
			m = m / 2
		} else if m%2 == 1 {
			m = 3*m + 1
		}
		count++
		if m == 1 {
			break
		}
	}
	return count
}
