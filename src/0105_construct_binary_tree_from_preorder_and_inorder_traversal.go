package main

import "slices"

func buildTree(preorder, inorder []int) *TreeNode {
	if len(preorder) == 0 {
		return nil
	}
	mid := slices.Index(inorder, preorder[0])
	return &TreeNode{preorder[0], buildTree(preorder[1:mid+1], inorder[:mid]), buildTree(preorder[mid+1:], inorder[mid+1:])}
}
