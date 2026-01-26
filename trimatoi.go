package piscine

func TrimAtoi(s string) int {
	arr := []byte(s)
	length := len(arr)
	out := []byte{}
	negative := 0
	nonegative := 0
	for i := 0; i < length; i++ {
		if arr[i] >= 48 && arr[i] <= 57 {
			out = append(out, arr[i]-48)
			if negative == 0 {
				nonegative = 1
			}
		} else if arr[i] == 45 {
			negative = 1
		}
	}

	lenout := len(out)
	numout := 0
	power := 1
	for i := lenout - 1; i >= 0; i-- {
		if lenout-1 == i {
			power = 1
		} else {
			power = 10 * power
		}

		numout = numout + (int(out[i]) * power)

	}
	if negative == 1 && nonegative != 1 {
		numout = numout * -1
	}
	return numout
}
