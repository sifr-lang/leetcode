package main

func preorderTraversal(root *TreeNode) []int {
	var result []int
	var stack []*TreeNode
	for root != nil || len(stack) > 0 {
		if root != nil {
			result = append(result, root.Val)
			stack = append(stack, root)
			root = root.Left
		} else {
			root = stack[len(stack)-1].Right
			stack = stack[:len(stack)-1]
		}
	}
	return result
}
