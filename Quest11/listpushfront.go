package piscine

func ListPushFront(l *List, data interface{}) {
	firstNode := &NodeL{Data: data, Next: l.Head}

	if l.Tail == nil {
		l.Head = firstNode
		l.Tail = firstNode
	} else {
		l.Head = firstNode
	}
}
