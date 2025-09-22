package piscine

func ListRemoveIf(l *List, data_ref interface{}) {
	var previous *NodeL = nil
	current := l.Head

	for current != nil {
		if current.Data == data_ref {
			if previous != nil {
				previous.Next = current.Next
			} else {
				l.Head = current.Next
			}
		} else {
			previous = current
		}
		current = current.Next
	}
}
