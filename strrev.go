package piscine

func StrRev(s string) string {
	y := []byte(s)
	length := len(y)
	var l []byte
	for i := 0; i < length; i++ {
		l = append(l, y[length-1-i])
	}
	s = string(l)
	return s
}
