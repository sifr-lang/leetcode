package main

func isSymmetric(root *TreeNode) bool { return root == nil || mirror(root.Left, root.Right) }

func mirror(a, b *TreeNode) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Val == b.Val && mirror(a.Left, b.Right) && mirror(a.Right, b.Left)
}
