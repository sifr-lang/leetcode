package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, minDiffInBST(&TreeNode{4, &TreeNode{2, &TreeNode{Val: 1}, &TreeNode{Val: 3}}, &TreeNode{Val: 6}}), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t, minDiffInBST(&TreeNode{1, &TreeNode{Val: 0}, &TreeNode{48, &TreeNode{Val: 12}, &TreeNode{Val: 49}}}), 1)
}
