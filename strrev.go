package piscine

// StrRev reverses a string and returns the result.
func StrRev(s string) string {
	y := []byte(s)
	length := len(y)
	l := make([]byte, length)
	for i := 0; i < length; i++ {
		l[i] = y[length-1-i]
	}
	return string(l)
}
