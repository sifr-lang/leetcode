package main

func maxDepth(root *TreeNode) int {
	type entry struct {
		node  *TreeNode
		depth int
	}
	stack := []entry{{root, 1}}
	depth := 0
	for len(stack) > 0 {
		e := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if e.node == nil {
			continue
		}
		depth = max(depth, e.depth)
		stack = append(stack, entry{e.node.Left, e.depth + 1}, entry{e.node.Right, e.depth + 1})
	}
	return depth
}
