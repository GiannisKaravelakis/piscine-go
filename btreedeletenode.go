package piscine

func BTreeDeleteNode(root, node *TreeNode) *TreeNode {
	if node.Right != nil {
		node.Right.Parent = node.Parent
		if node.Left != nil {
			node.Left.Parent = node.Right
		}
		if node.Parent.Left != nil {
			if node.Parent.Left == node {
				node.Parent.Left = node.Right
			}
		} else {
			node.Parent.Right = node.Right
		}
	}

	if node.Left != nil {
		node.Left.Parent = node.Parent

		if node.Parent.Left != nil {
			if node.Parent.Left == node {
				node.Parent.Left = node.Left
			}
		} else {
			node.Parent.Right = node.Left
		}
	}

	return root
}
