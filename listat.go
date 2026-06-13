package piscine

// ListAt returns the node at the given position in a linked list.
// Returns nil if the position is out of bounds.
func ListAt(l *NodeL, pos int) *NodeL {
	count := 0
	for l != nil {
		if count == pos {
			return l
		}
		l = l.Next
		count++
	}
	return nil
}
