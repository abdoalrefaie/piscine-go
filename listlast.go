package piscine

func ListLast(l *List) interface{} {
	if l.Tail == nil {
		return l.Tail
	} else {
		return l.Tail.Data
	}
}
