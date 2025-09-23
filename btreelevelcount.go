package piscine

func BTreeLevelCount(root *TreeNode) int {
	count := -1

	countTree(root, 0, &count)

	if count == -1 {
		count = 0
	}

	return count
}

func countTree(root *TreeNode, count int, counter *int) {
	if root != nil {
		count++
		if *counter < count {
			*counter = count
		}
		countTree(root.Left, count, counter)
		countTree(root.Right, count, counter)

		if *counter < count {
		}
	}
}
