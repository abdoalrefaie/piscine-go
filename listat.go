package piscine

func ListAt(l *NodeL, pos int) *NodeL {
	count := 0
	for l.Data != nil {

		if count == pos {
			return l
		}
		// l.Data = nil
		if l.Next != nil {
			l = l.Next
		} else {
			return nil
		}
		count++
	}
	return nil
}
