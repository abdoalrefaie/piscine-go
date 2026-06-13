package piscine

// AlphaCount returns the number of alphabetic characters (A-Z, a-z) in a string.
func AlphaCount(s string) int {
	arr := []byte(s)
	length := len(arr)
	count := 0
	for i := 0; i < length; i++ {
		if (arr[i] >= 65 && arr[i] <= 90) || (arr[i] >= 97 && arr[i] <= 122) {
			count++
		}
	}
	return count
}
