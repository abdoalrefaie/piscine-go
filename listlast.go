package piscine

// ListLast returns the data stored in the last node of a linked list.
// Returns nil if the list is empty.
func ListLast(l *List) interface{} {
	if l.Tail == nil {
		return nil
	}
	return l.Tail.Data
}
