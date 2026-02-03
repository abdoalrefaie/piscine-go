package piscine

func CollatzCountdown(start int) int {
	m := start
	count := 0
	for i := start; i >= 1; i-- {
		if m%2 == 0 {
			m = m / 2
		} else if start%2 == 0 {
			m = 3*m + 1
		}
		count++
		if m == 1 {
			break
		}

	}
	return count
}
