package piscine

func IsPrintable(s string) bool {
	arr := []byte(s)
	length := len(arr)
	upper := false
	for i := 0; i < length; i++ {
		if arr[i] >= 32 && arr[i] <= 127 {
			upper = true
		} else {
			upper = false
			break

		}
	}
	return upper
}
