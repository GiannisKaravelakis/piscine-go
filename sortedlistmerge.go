package piscine

func SortedListMerge(n1 *NodeI, n2 *NodeI) *NodeI {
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
}
