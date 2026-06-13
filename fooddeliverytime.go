package piscine

// FoodDeliveryTime returns the preparation time in minutes for a given menu item.
// Returns 404 for unknown items. Burger: 15min, Chips: 10min, Nuggets: 12min.
func FoodDeliveryTime(order string) int {
	switch order {
	case "burger":
		return 15
	case "chips":
		return 10
	case "nuggets":
		return 12
	}
	return 404
}
