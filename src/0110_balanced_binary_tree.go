package main

func isBalanced(root *TreeNode) bool {
	ok, _ := checkHeight(root)
	return ok
}

func checkHeight(node *TreeNode) (bool, int) {
	if node == nil {
		return true, 0
	}
	left, l := checkHeight(node.Left)
	right, r := checkHeight(node.Right)
	return left && right && max(l, r)-min(l, r) <= 1, 1 + max(l, r)
}
