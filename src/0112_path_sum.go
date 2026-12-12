package main

func hasPathSum(root *TreeNode, targetSum int) bool {
	if root == nil {
		return false
	}
	type entry struct {
		node      *TreeNode
		remaining int
	}
	stack := []entry{{root, targetSum - root.Val}}
	for len(stack) > 0 {
		e := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if e.node.Left == nil && e.node.Right == nil && e.remaining == 0 {
			return true
		}
		for _, child := range []*TreeNode{e.node.Left, e.node.Right} {
			if child != nil {
				stack = append(stack, entry{child, e.remaining - child.Val})
			}
		}
	}
	return false
}
