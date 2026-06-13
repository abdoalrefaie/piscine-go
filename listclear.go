package piscine

// ListClear removes all nodes from a linked list by setting Head and Tail to nil.
func ListClear(l *List) {
	l.Head = nil
	l.Tail = nil
}
