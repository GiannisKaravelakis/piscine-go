package piscine

func BTreeIsBinary(root *TreeNode) bool {
	check := true
	checkTree(root, &check)

	return check
}

func checkTree(root *TreeNode, check *bool) {
	if root != nil {
		if root.Left != nil {
			if root.Left.Data > root.Data {
				*check = false
			}
		}
		if root.Right != nil {
			if root.Right.Data < root.Data {
				*check = false
			}
		}

		if *check {
			checkTree(root.Left, check)
			checkTree(root.Right, check)
		}
	}
}
