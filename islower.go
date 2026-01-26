package piscine

func IsLower(s string) bool {
	arr := []byte(s)
	length := len(arr)
	upper := false
	for i := 0; i < length; i++ {
		if arr[i] >= 97 && arr[i] <= 122 {
			upper = true
		} else {
			upper = false
			break

		}
	}
	return upper
}
