package piscine

func FirstRune(s string) rune {
	arr := []byte(s)
	length := len(arr)
	for i := 0 ; i < length ; i++ {
		if (arr[i] >= 65 && arr[i] <= 90) || (arr[i] >= 97 && arr[i] <= 122) {
			return rune(arr[i])
			break
		}
	}
	return ' '
}