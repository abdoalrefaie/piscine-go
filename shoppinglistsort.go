package piscine

// ShoppingListSort sorts a slice of strings by their length in ascending order
// using bubble sort. Returns the slice unchanged if any two items have the same length.
func ShoppingListSort(slice []string) []string {
	for i := 0; i < len(slice); i++ {
		for z := 0; z < len(slice); z++ {
			if len(slice[z]) == len(slice[i]) && i != z {
				return slice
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
