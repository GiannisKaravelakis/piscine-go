package piscine

/*func SortedListMerge(n1 *NodeI, n2 *NodeI) *NodeI {
	current1 := n1
	var lastFrom2 int
	var lastNewNode *NodeI
	var first *NodeI

	for current1 != nil {
		current2 := n2
		for current2 != nil {
			if current1.Data > current2.Data && lastFrom2 <= current2.Data {
				newNode := &NodeI{Data: current2.Data, Next: lastNewNode}
				lastNewNode = newNode
				lastFrom2 = current2.Data
				if first == nil {
					first = newNode
				}
			}
			current2 = current2.Next
		}
		newNode := &NodeI{Data: current1.Data, Next: lastNewNode}
		lastNewNode = newNode
		if first == nil {
			first = newNode
		}
		current1 = current1.Next
	}

	return first
}*/

func SortedListMerge(n1 *NodeI, n2 *NodeI) *NodeI {
	var n3Head *NodeI
	var n3Tail *NodeI

	n1Current := n1
	n2Current := n2

	for n1Current != nil || n2Current != nil {
		n3Current := &NodeI{}

		if n1Current == nil {
			n3Current.Data = n2Current.Data
			n2Current = n2Current.Next
		} else if n2Current == nil {
			n3Current.Data = n1Current.Data
			n1Current = n1Current.Next
		} else {
			if n1Current.Data < n2Current.Data {
				n3Current.Data = n1Current.Data
				n1Current = n1Current.Next
			} else {
				n3Current.Data = n2Current.Data
				n2Current = n2Current.Next
			}
		}

		if n3Head == nil {
			n3Head = n3Current
			n3Tail = n3Current
		} else {
			n3Tail.Next = n3Current
			n3Tail = n3Current
		}
	}

	return n3Head
}
