package piscine

// TrimAtoi extracts the first integer substring from a string and converts it to int.
// A leading '-' before any digit makes the number negative.
func TrimAtoi(s string) int {
	arr := []byte(s)
	out := []byte{}
	negative := 0
	hasDigit := 0
	for i := 0; i < len(arr); i++ {
		if arr[i] >= '0' && arr[i] <= '9' {
			out = append(out, arr[i]-'0')
			if negative == 0 {
				hasDigit = 1
			}
		} else if arr[i] == '-' {
			negative = 1
		}
	}

	numout := 0
	power := 1
	for i := len(out) - 1; i >= 0; i-- {
		numout = numout + (int(out[i]) * power)
		if i > 0 {
			power = 10 * power
		}
	}
	if negative == 1 && hasDigit != 1 {
		numout = numout * -1
	}
	return numout
}
