package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, isValidBST(&TreeNode{2, &TreeNode{Val: 1}, &TreeNode{Val: 3}}), true)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isValidBST(&TreeNode{5, &TreeNode{Val: 1}, &TreeNode{4, &TreeNode{Val: 3}, &TreeNode{Val: 6}}}), false)
}
