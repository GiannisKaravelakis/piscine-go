package piscine

func SortListInsert(l *NodeI, data_ref int) *NodeI {
	current := l
	previous := l

	if current == nil {
		return &NodeI{Data: data_ref}
	}
	for current != nil {
		if current.Data > data_ref {
			newNode := &NodeI{Data: data_ref, Next: previous.Next}
			previous.Next = newNode
			return l
		}
		previous = current
		current = current.Next
	}

	newNode := &NodeI{Data: data_ref, Next: nil}
	previous.Next = newNode
	return l
}
