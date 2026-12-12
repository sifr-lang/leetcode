package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, kthSmallest(&TreeNode{3, &TreeNode{1, nil, &TreeNode{Val: 2}}, &TreeNode{Val: 4}}, 1), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t,
		kthSmallest(&TreeNode{5, &TreeNode{3, &TreeNode{2, &TreeNode{Val: 1}, nil}, &TreeNode{Val: 4}}, &TreeNode{Val: 6}}, 3),
		3,
	)
}
