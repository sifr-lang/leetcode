package main

import "math"

func isEvenOddTree(root *TreeNode) bool {
	if root == nil {
		return true
	}
	queue := []*TreeNode{root}
	even := true
	for len(queue) > 0 {
		prev := math.MaxInt
		if even {
			prev = math.MinInt
		}
		for range len(queue) {
			node := queue[0]
			queue = queue[1:]
			v := node.Val
			if even && (v%2 == 0 || v <= prev) || !even && (v%2 != 0 || v >= prev) {
				return false
			}
			prev = v
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		even = !even
	}
	return true
}
