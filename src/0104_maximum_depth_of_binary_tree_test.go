package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, maxDepth(&TreeNode{3, &TreeNode{Val: 9}, &TreeNode{20, &TreeNode{Val: 15}, &TreeNode{Val: 7}}}), 3)
}

func TestExample2(t *testing.T) {
	checkEqual(t, maxDepth(&TreeNode{1, nil, &TreeNode{Val: 2}}), 2)
}
