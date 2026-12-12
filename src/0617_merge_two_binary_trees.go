package main

func mergeTrees(a, b *TreeNode) *TreeNode {
	if a == nil && b == nil {
		return nil
	}
	if a == nil {
		a = &TreeNode{}
	}
	if b == nil {
		b = &TreeNode{}
	}
	return &TreeNode{a.Val + b.Val, mergeTrees(a.Left, b.Left), mergeTrees(a.Right, b.Right)}
}
