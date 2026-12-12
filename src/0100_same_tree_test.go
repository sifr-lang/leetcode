package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		isSameTree(&TreeNode{1, &TreeNode{Val: 2}, &TreeNode{Val: 3}}, &TreeNode{1, &TreeNode{Val: 2}, &TreeNode{Val: 3}}),
		true,
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isSameTree(&TreeNode{1, &TreeNode{Val: 2}, nil}, &TreeNode{1, nil, &TreeNode{Val: 2}}), false)
}

func TestExample3(t *testing.T) {
	checkEqual(t,
		isSameTree(&TreeNode{1, &TreeNode{Val: 2}, &TreeNode{Val: 1}}, &TreeNode{1, &TreeNode{Val: 1}, &TreeNode{Val: 2}}),
		false,
	)
}
