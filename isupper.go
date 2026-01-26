package piscine

func IsUpper(s string) bool {
	arr := []byte(s)
	length := len(arr)
	upper := false
	for i := 0; i < length; i++ {
		if arr[i] >= 65 && arr[i] <= 90 {
			upper = true
		} else {
			upper = false
			break

		}
	}
	return upper
}
