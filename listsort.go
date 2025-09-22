package piscine

type NodeI struct {
	Data int
	Next *NodeI
}

func ListSort(l *NodeI) *NodeI {
	listSize := 0
	current := l

	for current != nil {
		listSize++
		current = current.Next
	}

	unsortedSize := listSize

	for unsortedSize > 0 {
		current = l
		index := 0
		for index < unsortedSize-1 {
			if current.Data > current.Next.Data {
				current.Data, current.Next.Data = current.Next.Data, current.Data
			}
			current = current.Next
			index++
		}
		unsortedSize -= 1
	}

	return l
}
