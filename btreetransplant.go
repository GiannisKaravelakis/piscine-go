package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if node.Parent.Left == node {
		node.Parent.Left = rplc
	} else {
		node.Parent.Right = rplc
	}
	// rlpc.Parent = node.Parent
	return root
}
