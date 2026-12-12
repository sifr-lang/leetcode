package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		goodNodes(&TreeNode{3, &TreeNode{1, &TreeNode{Val: 3}, nil}, &TreeNode{4, &TreeNode{Val: 1}, &TreeNode{Val: 5}}}),
		4,
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t, goodNodes(&TreeNode{3, &TreeNode{3, &TreeNode{Val: 4}, &TreeNode{Val: 2}}, nil}), 3)
}

func TestExample3(t *testing.T) {
	checkEqual(t, goodNodes(&TreeNode{Val: 1}), 1)
}
