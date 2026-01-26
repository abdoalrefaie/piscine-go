package piscine

func IsAlpha(s string) bool {
	arr := []byte(s)
	length := len(arr)
	upper := false
	for i := 0; i < length; i++ {
		if (arr[i] >= 97 && arr[i] <= 122) || (arr[i] >= 65 && arr[i] <= 90) || (arr[i] >= 48 && arr[i] <= 57) {
			upper = true
		} else {
			upper = false
			break

		}
	}
	return upper
}
