package main

func inorderTraversal(root *TreeNode) []int {
	var values []int
	var visit func(*TreeNode)
	visit = func(node *TreeNode) {
		if node == nil {
			return
		}
		visit(node.Left)
		values = append(values, node.Val)
		visit(node.Right)
	}
	visit(root)
	return values
}
