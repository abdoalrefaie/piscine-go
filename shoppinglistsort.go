package piscine

func ShoppingListSort(slice []string) []string {
	for i := 0; i < len(slice); i++ {
		for z := 0; z < len(slice); z++ {
			if len(slice[z]) == len(slice[i]) && i != z {
				return []string{}
			}
		}
	}

	for i := 0; i < len(slice); i++ {
		for z := 0; z < len(slice)-1; z++ {
			if len(slice[z]) > len(slice[z+1]) {
				slice[z], slice[z+1] = slice[z+1], slice[z]
			}
		}
	}
	return slice
}
