package piscine

func BTreeApplyByLevel(root *TreeNode, f func(...interface{}) (int, error)) {
	previous := []*TreeNode{root}
	next := []*TreeNode{}

	for len(previous) > 0 {
		for _, tree := range previous {
			if tree.Left != nil {
				next = append(next, tree.Left)
			}
			if tree.Right != nil {
				next = append(next, tree.Right)
			}
			f(tree.Data)
		}

		previous = next
		next = nil
	}
}
