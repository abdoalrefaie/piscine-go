package piscine

func IsPrime(nb int) bool {
	if nb == 1 || nb <= 0 {
		return false
	} else if nb == 2 {
		return true
	}
	if nb%2 == 0 {
		return false
	} else {
		for i := 3; i < (nb / 2); i++ {
			if nb%i == 0 {
				return false
				break
			} else if i == (nb/2)-1 {
				break
			}
		}
	}
	return true
}
