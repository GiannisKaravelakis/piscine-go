package piscine

func BTreeLevelCount(root *TreeNode) int {
	stack := []*TreeNode{}
	current := root
	count := 0

	for current != nil || len(stack) > 0 {
		if len(stack) > 0 {
			current = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
		}
		for current != nil {
			if current.Right != nil {
				stack = append(stack, current.Right)
			}
			count++
			current = current.Left
		}
	}

	return count
}
