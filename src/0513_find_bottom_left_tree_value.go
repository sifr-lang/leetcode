package main

func findBottomLeftValue(root *TreeNode) int {
	deepest, value := -1, 0
	var visit func(*TreeNode, int)
	visit = func(node *TreeNode, depth int) {
		if node == nil {
			return
		}
		if depth > deepest {
			deepest, value = depth, node.Val
		}
		visit(node.Left, depth+1)
		visit(node.Right, depth+1)
	}
	visit(root, 0)
	return value
}
