package piscine

// Rot14 applies the ROT14 cipher to a string, shifting each letter by 14 positions
// and wrapping around the alphabet. Non-alphabetic characters are left unchanged.
func Rot14(s string) string {
	var out string
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			m := byte(r + 14)
			if m <= 'Z' {
				out = out + string(m)
			} else {
				out = out + string(byte((r+14-'Z')+'A'-1))
			}
		} else if r >= 'a' && r <= 'z' {
			m := byte(r + 14)
			if m <= 'z' {
				out = out + string(m)
			} else {
				out = out + string(byte((r+14-'z')+'a'-1))
			}
		} else {
			out = out + string(r)
		}
	}
	return out
}
