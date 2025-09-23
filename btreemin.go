package piscine

func BTreeMin(root *TreeNode) *TreeNode {
	var min *TreeNode = root
	var value *string = &root.Data

	MinTreeValue(root, &min, value)

	return min
}

func MinTreeValue(root *TreeNode, min **TreeNode, value *string) {
	if root != nil {
		if root.Data < *value {
			*min = root
			*value = root.Data
		}

		MinTreeValue(root.Left, min, value)
		MinTreeValue(root.Right, min, value)
	}
}
