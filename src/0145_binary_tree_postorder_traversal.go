package main

func postorderTraversal(root *TreeNode) []int {
	type entry struct {
		node    *TreeNode
		visited bool
	}
	stack := []entry{{root, false}}
	var result []int
	for len(stack) > 0 {
		e := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if e.node == nil {
			continue
		}
		if e.visited {
			result = append(result, e.node.Val)
			continue
		}
		stack = append(stack, entry{e.node, true}, entry{e.node.Right, false}, entry{e.node.Left, false})
	}
	return result
}
