package piscine

func ListReverse(l *List) {
	var previous *NodeL = nil
	current := l.Head
	l.Tail = l.Head

	for current != nil {
		next := current.Next
		current.Next = previous
		previous = current
		current = next
	}

	l.Head = previous
}
