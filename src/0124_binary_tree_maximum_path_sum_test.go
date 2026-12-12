package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxPathSum(&TreeNode{1, &TreeNode{Val: 2}, &TreeNode{Val: 3}}), 6)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxPathSum(&TreeNode{-10, &TreeNode{Val: 9}, &TreeNode{20, &TreeNode{Val: 15}, &TreeNode{Val: 7}}}), 42)
}
