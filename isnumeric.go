package piscine

func IsNumeric(s string) bool {
	arr := []byte(s)
	length := len(arr)
	upper := false
	for i := 0; i < length; i++ {
		if arr[i] >= 48 && arr[i] <= 57 {
			upper = true
		} else {
			upper = false
			break

		}
	}
	return upper
}
