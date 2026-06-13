package piscine

// ListReverse reverses the linked list by swapping the Data values.
func ListReverse(l *List) {
	if l.Head == nil {
		return
	}

	values := []interface{}{}
	current := l.Head
	for current != nil {
		values = append(values, current.Data)
		current = current.Next
	}

	current = l.Head
	for i := len(values) - 1; i >= 0; i-- {
		current.Data = values[i]
		current = current.Next
	}
}
