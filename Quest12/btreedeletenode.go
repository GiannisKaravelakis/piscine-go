package piscine

func BTreeDeleteNode(root, node *TreeNode) *TreeNode {
	if root == nil || node == nil {
		return root
	}

	// If the node to delete has smaller value, go left
	if node.Data < root.Data {
		root.Left = BTreeDeleteNode(root.Left, node)
	} else if node.Data > root.Data {
		// If the node to delete has greater value, go right
		root.Right = BTreeDeleteNode(root.Right, node)
	} else {
		// Node found - delete it

		// Case 1: no child or one child
		if root.Left == nil {
			return root.Right
		} else if root.Right == nil {
			return root.Left
		}

		// Case 2: two children
		// Find the inorder successor (smallest in right subtree)
		minNode := findMin(root.Right)
		root.Data = minNode.Data

		// Delete the inorder successor
		root.Right = BTreeDeleteNode(root.Right, minNode)
	}

	return root
}

func findMin(node *TreeNode) *TreeNode {
	current := node
	for current.Left != nil {
		current = current.Left
	}
	return current
}
