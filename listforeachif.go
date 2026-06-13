package piscine

// IsPositiveNode returns true if the node's data is a positive integer.
func IsPositiveNode(node *NodeL) bool {
	switch node.Data.(type) {
	case int, float32, float64, byte:
		return node.Data.(int) > 0
	default:
		return false
	}
}

// IsAlNode returns true if the node's data is a non-numeric type (e.g. string).
func IsAlNode(node *NodeL) bool {
	switch node.Data.(type) {
	case int, float32, float64, byte:
		return false
	default:
		return true
	}
}

// ListForEachIf applies the function f to nodes in the list that satisfy the condition cond.
func ListForEachIf(l *List, f func(*NodeL), cond func(*NodeL) bool) {
	it := l.Head
	for it != nil {
		if cond(it) {
			f(it)
		}
		it = it.Next
	}
}
