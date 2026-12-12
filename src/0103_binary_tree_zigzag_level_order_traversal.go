package main

import "slices"

func zigzagLevelOrder(root *TreeNode) [][]int {
	if root == nil {
		return nil
	}
	queue := []*TreeNode{root}
	var result [][]int
	for len(queue) > 0 {
		level := make([]int, len(queue))
		for i := range level {
			node := queue[0]
			queue = queue[1:]
			level[i] = node.Val
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
		if len(result)%2 != 0 {
			slices.Reverse(level)
		}
		result = append(result, level)
	}
	return result
}
