package piscine

// IsLower returns true if the string contains only lowercase letters (a-z).
func IsLower(s string) bool {
	arr := []byte(s)
	for i := 0; i < len(arr); i++ {
		if arr[i] < 97 || arr[i] > 122 {
			return false
		}
	}
	return len(arr) > 0
}
