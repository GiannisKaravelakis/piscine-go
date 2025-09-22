package piscine

func SortListInsert(l *NodeI, data_ref int) *NodeI {
	current := l
	var previous *NodeI

	if current == nil {
		return &NodeI{Data: data_ref}
	}
	for current != nil {
		if current.Data > data_ref {
			newNode := &NodeI{Data: data_ref, Next: current}
			if previous == nil {
				return newNode
			} else {
				previous.Next = newNode
				if current == l {
					return newNode
				}
			}
			return l
		}
		previous = current
		current = current.Next
	}

	newNode := &NodeI{Data: data_ref, Next: nil}
	previous.Next = newNode
	return l
}
