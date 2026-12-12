package main

import "testing"

func TestExample1(t *testing.T) {
	checkEqual(t, findBottomLeftValue(&TreeNode{2, &TreeNode{Val: 1}, &TreeNode{Val: 3}}), 1)
}

func TestExample2(t *testing.T) {
	checkEqual(t,
		findBottomLeftValue(&TreeNode{
			1,
			&TreeNode{2, &TreeNode{Val: 4}, nil},
			&TreeNode{3, &TreeNode{5, &TreeNode{Val: 7}, nil}, &TreeNode{Val: 6}},
		}),
		7,
	)
}
