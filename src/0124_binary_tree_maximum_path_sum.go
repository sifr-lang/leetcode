package main

import "math"

func maxPathSum(root *TreeNode) int {
	best, _ := paths(root)
	return best
}

// Return the best path anywhere in this subtree and the best downward path.
func paths(node *TreeNode) (int, int) {
	if node == nil {
		return math.MinInt, 0
	}
	left, l := paths(node.Left)
	right, r := paths(node.Right)
	return max(left, right, node.Val+max(l, 0)+max(r, 0)), node.Val + max(l, r, 0)
}
