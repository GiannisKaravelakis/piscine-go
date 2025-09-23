package piscine

func BTreeApplyPostorder(root *TreeNode, f func(...interface{}) (int, error)) {
	if root != nil {
		BTreeApplyInorder(root.Left, f)
		current := root
		for current != nil {
			f(current.Data)
			current = current.Right
		}
		f(root.Data)
	}
}
