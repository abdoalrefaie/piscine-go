package piscine

type NodeL struct {
	Data interface{}
	Next *NodeL
}

type List struct {
	Head *NodeL
	Tail *NodeL
}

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
