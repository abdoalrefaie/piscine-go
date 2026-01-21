package piscine

func StrLen(s string) int {
	y := []byte(s)
	length := len(y)
	l := 0
	for i := 0; i < length; i++ {
		if y[i] < 127 {
			l++
		} else {
			l++
			i++
		}
	}
	return l
}
