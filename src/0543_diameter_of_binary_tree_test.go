package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, diameterOfBinaryTree(&TreeNode{1, &TreeNode{2, &TreeNode{Val: 4}, &TreeNode{Val: 5}}, &TreeNode{Val: 3}}), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, diameterOfBinaryTree(&TreeNode{1, &TreeNode{Val: 2}, nil}), 1)
}
