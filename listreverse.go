package piscine

import "fmt"

func ListReverse(l *List) {
	if l.Head == nil {
		return
	}

	// نجمع القيم في slice
	values := []interface{}{}
	current := l.Head
	for current != nil {
		values = append(values, current.Data)
		current = current.Next
	}

	fmt.Println(values)
	// نمشي تاني ونغير القيم بالعكس
	current = l.Head
	for i := len(values) - 1; i >= 0; i-- {
		current.Data = values[i]
		current = current.Next
	}
}
