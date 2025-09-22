package piscine

func ListPushFront(l *List, data interface{}) {
	firstNode := &NodeL{Data: data, Next: l.Tail}

	if l.Head == nil {
		l.Head = firstNode
		l.Tail = firstNode
	} else {
		l.Head.Next = firstNode
		l.Head = firstNode
	}
}
