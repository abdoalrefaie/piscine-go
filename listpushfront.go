package piscine

// ListPushFront adds a new node with the given data at the front of the linked list.
func ListPushFront(l *List, data interface{}) {
	nn := NodeL{Data: data}
	if l.Head == nil {
		l.Head = &nn
		l.Tail = &nn
	} else {
		l.Tail.Next = &nn
		l.Tail = &nn
	}
}














/* 
func ListPushFront(l *List, data interface{}) {
	nn := NodeL{Data: data}

	if l.Head == nil {
		l.Head = &nn
		// l.Tail = nn
	} else {
			nn.Next = l.Head
			l.Head = &nn
		// l.Head.Next = nn
	}
}
 */