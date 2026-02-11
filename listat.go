package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	count := 0
	for l.Next != nil {

		if count == pos {
			return l
		}
		// l.Data = nil
		if l.Next != nil {
			l = l.Next
		}
		count++
	}
	return nil
}
