package piscine

// StrLen returns the number of runes in a string by counting bytes
// and treating multi-byte sequences (byte >= 127) as a single rune.
func StrLen(s string) int {
	y := []byte(s)
	length := len(y)
	l := 0
	for i := 0; i < length; i++ {
		l++
		if y[i] >= 127 {
			i++
		}
	}
	return l
}
