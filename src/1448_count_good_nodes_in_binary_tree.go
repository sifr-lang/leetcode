package main

import "math"

func goodNodes(root *TreeNode) int {
	type entry struct {
		node    *TreeNode
		highest int
	}
	stack := []entry{{root, math.MinInt}}
	count := 0
	for len(stack) > 0 {
		e := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if e.node == nil {
			continue
		}
		if e.node.Val >= e.highest {
			count++
		}
		highest := max(e.highest, e.node.Val)
		stack = append(stack, entry{e.node.Left, highest}, entry{e.node.Right, highest})
	}
	return count
}
