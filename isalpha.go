package piscine

// IsAlpha returns true if the string contains only alphanumeric characters (A-Z, a-z, 0-9).
func IsAlpha(s string) bool {
	arr := []byte(s)
	length := len(arr)
	for i := 0; i < length; i++ {
		if !((arr[i] >= 97 && arr[i] <= 122) || (arr[i] >= 65 && arr[i] <= 90) || (arr[i] >= 48 && arr[i] <= 57)) {
			return false
		}
	}
	return len(arr) > 0
}
