package piscine

func BTreeMax(root *TreeNode) *TreeNode {
	var max *TreeNode = root
	var value *string = &root.Data

	MaxTreeValue(root, &max, value)

	return max
}

func MaxTreeValue(root *TreeNode, max **TreeNode, value *string) {
	if root != nil {
		if root.Data > *value {
			max = &root
			*value = root.Data
		}

		MaxTreeValue(root.Left, max, value)
		MaxTreeValue(root.Right, max, value)
	}
}
