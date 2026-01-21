package piscine

import "unicode/utf8"

func StrLen(s string) int {
	length := utf8.RuneCountInString(s)
	return length
}
