package main

func isValidBST(root *TreeNode) bool {
	values := inorder(root)
	for i := 1; i < len(values); i++ {
		if values[i-1] >= values[i] {
			return false
		}
	}
	return true
}

func inorder(node *TreeNode) []int {
	if node == nil {
		return nil
	}
	values := append(inorder(node.Left), node.Val)
	return append(values, inorder(node.Right)...)
}
