package piscine

func ListLast(l *List) interface{} {
	if l.Tail == nil {
		return nil
	} else {
		return l.Tail.Data
	}
}
