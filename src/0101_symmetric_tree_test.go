package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t,
		isSymmetric(&TreeNode{
			1,
			&TreeNode{2, &TreeNode{Val: 3}, &TreeNode{Val: 4}},
			&TreeNode{2, &TreeNode{Val: 4}, &TreeNode{Val: 3}},
		}),
		true,
	)
}

func TestExample2(t *testing.T) {
	checkEqual(t, isSymmetric(&TreeNode{1, &TreeNode{2, nil, &TreeNode{Val: 3}}, &TreeNode{2, nil, &TreeNode{Val: 3}}}), false)
}
