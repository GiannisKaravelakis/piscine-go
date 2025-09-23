package piscine

func BTreeMax(root *TreeNode) *TreeNode {
	var max *TreeNode = root

	MaxTreeValue(root, max)

	return max
}

func MaxTreeValue(root *TreeNode, max *TreeNode) {
	if root != nil {
		if root.Data > max.Data {
			max = root
		}

		MaxTreeValue(root.Left, max)
		MaxTreeValue(root.Right, max)
	}
}
