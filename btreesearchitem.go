package piscine

import "fmt"

func BTreeSearchItem(root *TreeNode, elem string) *TreeNode {
	stack := []*TreeNode{}
	current := root

	for current != nil || len(stack) > 0 {
		if len(stack) > 0 {
			current = stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			fmt.Println("test1")
		}
		for current != nil {
			if current.Right != nil {
				stack = append(stack, current.Right)
			}
			if current.Data == elem {
				return current
			}
			current = current.Left
			fmt.Println("test2")
		}
	}

	return nil
}
