package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		isSubtree(
			&TreeNode{3, &TreeNode{4, &TreeNode{Val: 1}, &TreeNode{Val: 2}}, &TreeNode{Val: 5}},
			&TreeNode{4, &TreeNode{Val: 1}, &TreeNode{Val: 2}},
		),
		true,
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t,
		isSubtree(
			&TreeNode{3, &TreeNode{4, &TreeNode{Val: 1}, &TreeNode{2, &TreeNode{Val: 0}, nil}}, &TreeNode{Val: 5}},
			&TreeNode{4, &TreeNode{Val: 1}, &TreeNode{Val: 2}},
		),
		false,
	)
}
