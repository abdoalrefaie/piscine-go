package piscine

func FirstRune(s string) rune {
	arr := []byte(s)
	length := len(arr)
	for i := 0; i < length; i++ {
		if arr[i] >= 0 && arr[i] <= 127 {
			return rune(arr[i])
			break
		}
	}
	return ' '
}
