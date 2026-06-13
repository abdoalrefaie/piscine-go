package piscine

// ListPushBack adds a new node with the given data at the end of the linked list.
func ListPushBack(l *List, data interface{}) {
	nn := &NodeL{Data: data}

	if l.Head == nil {
		l.Head = nn
		l.Tail = nn
	} else {
		l.Tail.Next = nn
		l.Tail = nn
	}
}
