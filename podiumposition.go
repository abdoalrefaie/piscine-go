package piscine

// PodiumPosition sorts a slice of podium entries by the first character of the first element
// using bubble sort. Returns the sorted [][]string.
func PodiumPosition(podium [][]string) [][]string {
	if len(podium) == 0 {
		return [][]string{}
	}
	for i := 0; i < len(podium); i++ {
		if len(podium[i][0]) == 0 {
			return podium
		}
		s := []byte(podium[i][0])
		fv := s[0]
		if fv > '9' || fv < '0' {
			return podium
		}
	}

	for i := 0; i < len(podium); i++ {
		for z := 0; z < len(podium)-1; z++ {
			m := []byte(podium[z][0])
			f := m[0]
			l := []byte(podium[z+1][0])
			f1 := l[0]
			if f > f1 {
				podium[z][0], podium[z+1][0] = podium[z+1][0], podium[z][0]
			}
		}
	}
	return podium
}
