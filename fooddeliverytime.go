package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	var out food
	switch order {
	case "burger":
		out.preptime = 15
		return out.preptime
	case "chips":
		out.preptime = 10
		return out.preptime
	case "nuggets":
		out.preptime = 12
		return out.preptime
	}
	return 404
}
