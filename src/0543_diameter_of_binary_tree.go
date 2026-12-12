package main

func diameterOfBinaryTree(root *TreeNode) int {
	diameter, _ := measure(root)
	return diameter
}

func measure(node *TreeNode) (int, int) {
	if node == nil {
		return 0, 0
	}
	left, l := measure(node.Left)
	right, r := measure(node.Right)
	return max(left, right, l+r), 1 + max(l, r)
}
