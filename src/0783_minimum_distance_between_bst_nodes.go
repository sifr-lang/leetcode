package main

import "math"

func minDiffInBST(root *TreeNode) int {
	var prev *TreeNode
	best := math.MaxInt
	var visit func(*TreeNode)
	visit = func(node *TreeNode) {
		if node == nil {
			return
		}
		visit(node.Left)
		if prev != nil {
			best = min(best, node.Val-prev.Val)
		}
		prev = node
		visit(node.Right)
	}
	visit(root)
	return best
}
