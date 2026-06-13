package piscine

// NodeL represents a node in a singly linked list.
type NodeL struct {
	Data interface{}
	Next *NodeL
}

// List represents a singly linked list with head and tail pointers.
type List struct {
	Head *NodeL
	Tail *NodeL
}

// ListSize returns the number of nodes in the linked list.
func ListSize(l *List) int {
	count := 0
	for l.Head != nil {
		l.Head = l.Head.Next
		count++
	}
	return count
}
