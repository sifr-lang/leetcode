package main

func widthOfBinaryTree(root *TreeNode) int {
	if root == nil {
		return 0
	}
	type entry struct {
		node *TreeNode
		pos  int
	}
	queue := []entry{{root, 0}}
	width := 0
	for len(queue) > 0 {
		base := queue[0].pos
		width = max(width, queue[len(queue)-1].pos-base+1)
		for range len(queue) {
			e := queue[0]
			queue = queue[1:]
			left := 2 * (e.pos - base)
			if e.node.Left != nil {
				queue = append(queue, entry{e.node.Left, left})
			}
			if e.node.Right != nil {
				queue = append(queue, entry{e.node.Right, left + 1})
			}
		}
	}
	return width
}
