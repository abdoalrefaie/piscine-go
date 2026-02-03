package piscine

func CollatzCountdown(start int) int {
	if start <= 0 {
		return -1
	}
	m := start
	count := 0
	for i := start; i >= -4; i-- {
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
