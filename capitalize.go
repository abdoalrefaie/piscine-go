package piscine

// Capitalize capitalizes the first letter of each word in a string
// and lowercases the remaining letters. Words are separated by non-alphanumeric characters.
func Capitalize(s string) string {
	arr := []byte(s)
	length := len(arr)
	out := []byte{}
	firstword := 0

	for i := 0; i < length; i++ {
		isLower := arr[i] >= 97 && arr[i] <= 122
		isUpper := arr[i] >= 65 && arr[i] <= 90
		isDigit := arr[i] >= 48 && arr[i] <= 57
		isAlphaNum := isLower || isUpper || isDigit

		if isAlphaNum {
			if isLower && firstword == 0 {
				out = append(out, arr[i]-32)
				firstword = 1
			} else if (isUpper || isDigit) && firstword == 0 {
				out = append(out, arr[i])
				firstword = 1
			} else if isUpper && firstword == 1 {
				out = append(out, arr[i]+32)
			} else {
				out = append(out, arr[i])
			}
		} else {
			out = append(out, arr[i])
			firstword = 0
		}
	}
	return string(out)
}
