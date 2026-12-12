package main

func levelOrder(root *TreeNode) [][]int {
	type entry struct {
		node  *TreeNode
		depth int
	}
	var result [][]int
	stack := []entry{{root, 0}}
	for len(stack) > 0 {
		e := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if e.node == nil {
			continue
		}
		if len(result) == e.depth {
			result = append(result, nil)
		}
		result[e.depth] = append(result[e.depth], e.node.Val)
		stack = append(stack, entry{e.node.Right, e.depth + 1}, entry{e.node.Left, e.depth + 1})
	}
	return result
}
