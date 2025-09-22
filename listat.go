package piscine

/*func ListAt(l *NodeL, pos int) *NodeL {
	count := 0

	for l.Next != nil {
		if count == pos {
			return l
		}
		count++
		l.Next = l.Data
	}

	return nil
}*/

func ListAt(l *NodeL, pos int) *NodeL {
	if l == nil {
		return nil
	}

	if pos == 0 {
		return l
	}

	return ListAt(l.Next, pos-1)
}
