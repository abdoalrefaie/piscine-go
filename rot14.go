package piscine

func Rot14(s string) string {
	var out string
	var check byte
	for _, r := range s {
		if r >= 65 && r <= 90 {
			m := byte(r + 14)
			check = m
			if check <= 90 {
				out = out + string(rune(m))
				continue
			} else {
				m = byte((r + 14 - 90) + 64)
				out = out + string(rune(m))
				continue
			}
		}
		if r >= 97 && r <= 122 {
			m := byte(r + 14)
			check = m
			if check <= 122 {
				out = out + string(rune(m))
				continue
			} else {
				m = byte((r + 14 - 122) + 96)
				out = out + string(rune(m))
				continue
			}
		}
		out = out + string(r)
	}
	return out
}
