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
			} else if node.Parent.Right == node {
				node.Parent.Right = node.Left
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
			} else if node.Parent.Right == node {
				node.Parent.Right = node.Left
			}
		} else {
			node.Parent.Right = node.Left
		}
	}

	if node.Right == nil && node.Left == nil {
		if node.Parent.Left != nil {
			if node.Parent.Left == node {
				node.Parent.Left = nil
			} else if node.Parent.Right == node {
				node.Parent.Right = node.Left
			}
		} else {
			node.Parent.Right = nil
		}
	}

	return root
}
